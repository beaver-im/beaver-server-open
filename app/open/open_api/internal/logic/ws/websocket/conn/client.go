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

package conn

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	"github.com/beaver-im/beaver-server-open/common/wsEnum/wsCommandConst"
	ws_response "github.com/beaver-im/beaver-server-open/types/ws/response"
	type_struct "github.com/beaver-im/beaver-server-open/types/ws/types"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/gorilla/websocket"
)

// Client 单个机器人 WebSocket 连接封装，带独立写互斥锁，解决并发写问题。
//
// 与用户侧 ws_api 的 Client 结构一致：帧格式复用 ws_api/types 与 ws_api/response，
// 保证机器人连接与用户连接说出同一种「话」。
//
// lastSentSeq 记录本连接已成功写出的最大可靠投递游标（受 Mu 保护），
// 与客户端 ACK 配合：ACK 负责从 Redis 删除已确认事件，lastSentSeq 负责避免本连接重复推送。
type Client struct {
	Conn        *websocket.Conn
	Mu          sync.Mutex
	lastSentSeq int64
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{Conn: conn}
}

// SetLastSentSeq 设置/推进连接的已发送游标（重连时来自 lastEventId）。
func (c *Client) SetLastSentSeq(seq int64) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if seq > c.lastSentSeq {
		c.lastSentSeq = seq
	}
}

// LastSentSeq 读取当前已发送游标。
func (c *Client) LastSentSeq() int64 {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	return c.lastSentSeq
}

// SendDeliveryFrames 按 seq 升序推送可靠投递帧，逐帧推进 lastSentSeq。
// 任一帧写失败即停止（不推进游标），由下一次在线推送或重连补推从断点续传。
func (c *Client) SendDeliveryFrames(frames []delivery.Frame, logger *beaverlog.Logger, digitalID string) {
	c.Mu.Lock()
	defer c.Mu.Unlock()

	for _, f := range frames {
		if f.Seq <= c.lastSentSeq {
			continue
		}
		if err := c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
			logger.Error(model.LogMsg{
				Text: "设置可靠投递写超时失败",
				Data: map[string]any{"digitalId": digitalID, "seq": f.Seq, "err": err.Error()},
			})
			return
		}
		if err := c.Conn.WriteMessage(websocket.TextMessage, f.Bytes); err != nil {
			logger.Error(model.LogMsg{
				Text: "推送可靠投递帧失败",
				Data: map[string]any{"digitalId": digitalID, "seq": f.Seq, "err": err.Error()},
			})
			return
		}
		c.lastSentSeq = f.Seq
	}
}

// SafeSend 线程安全发送业务消息（含 content/data 层）
func (c *Client) SafeSend(command wsCommandConst.Command, content type_struct.WsContent) error {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	return ws_response.WsResponse(c.Conn, command, content)
}

// SafeSendControl 线程安全发送控制帧（PING/PONG/ACK，无 content/data 层）
func (c *Client) SafeSendControl(frame type_struct.WsControlFrame) error {
	c.Mu.Lock()
	defer c.Mu.Unlock()

	data, err := json.Marshal(frame)
	if err != nil {
		logger.Error(model.LogMsg{
			Text: "序列化控制帧失败",
			Data: map[string]any{"err": err.Error()},
		})
		return err
	}
	// 设置写入超时，防止受之前写入留下的 deadline 影响
	_ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err = c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
		logger.Error(model.LogMsg{
			Text: "发送控制帧失败",
			Data: map[string]any{"data": string(data), "err": err.Error()},
		})
	}
	return err
}
