/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package ws_public

import (
	"context"
	"net/http"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	ws "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket"
	ws_auth "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/auth"
	ws_conn "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/conn"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/heartbeat"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/gorilla/websocket"
)

// OpenWsLogic 开放平台机器人长连接入口。
//
// 连接生命周期：鉴权（oauthId + ticket）→ 升级 → 注册到独立注册表 → 心跳 + 消息循环。
// 与用户侧 ws_api 的关键区别：不调用 coreonline，机器人不进入「在线用户」集合。
type OpenWsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 建立长连接（WebSocket 升级；本端点不返回 JSON，升级后走 WS 帧协议）
func NewOpenWsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenWsLogic {
	return &OpenWsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("open_ws", ctx),
	}
}

func (l *OpenWsLogic) OpenWs(req *types.OpenWsReq, w http.ResponseWriter, r *http.Request) (resp *types.OpenWsRes, err error) {
	// 1. 鉴权先于升级执行：校验失败直接以 HTTP 状态码拒绝，不建立连接
	identity, authErr := ws_auth.VerifyDigitalToken(l.svcCtx.DB, l.svcCtx.Config.S2S.Secret, req.DigitalKey, req.Ticket)
	if authErr != nil {
		l.logger.Error(model.LogMsg{
			Text: "机器人长连接鉴权失败",
			Data: map[string]any{"digitalKey": req.DigitalKey, "remoteAddr": r.RemoteAddr, "err": authErr.Error()},
		})
		http.Error(w, authErr.Error(), http.StatusUnauthorized)
		return nil, nil
	}

	// 2. 升级 HTTP → WebSocket
	upGrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	wsConn, err := upGrader.Upgrade(w, r, nil)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "机器人长连接升级失败",
			Data: map[string]any{"digitalKey": identity.DigitalKey, "err": err.Error()},
		})
		return nil, nil
	}

	// 3. 配置连接参数（读超时 + Pong 续期）
	l.configureConn(wsConn)

	client := ws_conn.NewClient(wsConn)
	addr := wsConn.RemoteAddr().String()
	// 重连游标：客户端最后确认处理的 seq，用于按序补推离线期间未确认的事件
	client.SetLastSentSeq(delivery.ParseCursor(req.LastEventId))

	// 4. 注册到独立注册表（key = digitalId），同一机器人重复建连会踢掉旧连接
	if kicked := ws_conn.Register(identity.DigitalID, client); kicked > 0 {
		l.logger.Info(model.LogMsg{
			Text: "机器人长连接已接管旧连接",
			Data: map[string]any{"digitalId": identity.DigitalID, "kicked": kicked},
		})
	}
	l.logger.Info(model.LogMsg{
		Text: "机器人长连接已建立",
		Data: map[string]any{
			"digitalKey":  identity.DigitalKey,
			"digitalId":   identity.DigitalID,
			"remoteAddr":  addr,
			"lastEventId": req.LastEventId,
		},
	})

	// 4.5 对账累计 ACK（防止上次连接的 ACK 帧丢失导致队列残留），再补推未确认事件
	if req.LastEventId != "" {
		if err := delivery.Ack(l.svcCtx.Redis, identity.DigitalID, req.LastEventId); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "重连对账ACK失败",
				Data: map[string]any{"digitalId": identity.DigitalID, "lastEventId": req.LastEventId, "err": err.Error()},
			})
		}
	}
	ws_conn.PushPending(identity.DigitalID, l.svcCtx.Redis)

	defer func() {
		_ = wsConn.Close()
		ws_conn.Unregister(identity.DigitalID, addr)
		l.logger.Info(model.LogMsg{
			Text: "机器人长连接已断开",
			Data: map[string]any{"digitalKey": identity.DigitalKey, "digitalId": identity.DigitalID, "remoteAddr": addr},
		})
	}()

	// 5. 启动服务端主动心跳
	hbManager := heartbeat.NewManager(client, identity.DigitalID, wsPingPeriod, wsWriteWait)
	defer hbManager.Stop()
	hbManager.Start()

	// 6. 消息循环（阻塞至连接关闭）：连接注册用平台主键，消息收发用工号
	ws.HandleDigitalMessages(l.ctx, l.svcCtx, identity.DigitalID, identity.UserID, client)

	return nil, nil
}

// 长连接调优参数：固定值，不再走 yaml 配置。
const (
	wsMaxMessageSize = 1 << 20           // 单帧读上限 1MB
	wsPongWait       = 300 * time.Second // 读超时，收到 Pong 帧即续期
	wsPingPeriod     = 30 * time.Second  // 服务端主动 ping 间隔
	wsWriteWait      = 10 * time.Second  // 单次写超时
)

// configureConn 设置读限制与读超时；收到 Pong 帧即续期。
func (l *OpenWsLogic) configureConn(wsConn *websocket.Conn) {
	wsConn.SetReadLimit(wsMaxMessageSize)
	_ = wsConn.SetReadDeadline(time.Now().Add(wsPongWait))
	wsConn.SetPongHandler(func(string) error {
		return wsConn.SetReadDeadline(time.Now().Add(wsPongWait))
	})
}
