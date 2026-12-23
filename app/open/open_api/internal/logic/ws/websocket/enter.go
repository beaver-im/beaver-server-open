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

package ws

import (
	"context"
	"encoding/json"

	"github.com/beaver-im/beaver-server-open/common/wsEnum/wsCommandConst"
	type_struct "github.com/beaver-im/beaver-server-open/types/ws/types"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	ws_conn "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/conn"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/handler/chat_message"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/heartbeat"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"

	"github.com/gorilla/websocket"
)

// inboundFrame 机器人上行帧。
//
// 同时容纳两种形状：
//   - 控制帧：{ "command": "ACK", "messageId": "<seq>", "timestamp": 0 } —— 字段在顶层
//   - 业务帧：{ "command": "CHAT_MESSAGE", "content": {} }                —— 对齐 ws_api 的 WsMessage
type inboundFrame struct {
	Command   wsCommandConst.Command `json:"command"`
	MessageID string                 `json:"messageId"`
	Timestamp int64                  `json:"timestamp"`
	Content   *type_struct.WsContent `json:"content"`
}

// HandleDigitalMessages 机器人连接的消息循环。
//
// 与用户侧最大的区别：机器人的「回复」不走 WS，统一走 OAPI
// （POST /beaver-open/api/open/agent_public/v1/send_message），因此上行只有：
// 心跳、ACK 累计确认，以及流式增量（chat_message_stream_send）。
func HandleDigitalMessages(ctx context.Context, svcCtx *svc.ServiceContext, digitalID, userID string, client *ws_conn.Client) {
	logger := beaverlog.New("open_ws_handle", ctx)

	for {
		_, p, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error(model.LogMsg{
					Text: "机器人连接异常关闭",
					Data: map[string]any{"digitalId": digitalID, "err": err.Error()},
				})
			} else {
				logger.Info(model.LogMsg{
					Text: "机器人连接正常关闭",
					Data: map[string]any{"digitalId": digitalID},
				})
			}
			break
		}

		var frame inboundFrame
		if err = json.Unmarshal(p, &frame); err != nil {
			logger.Error(model.LogMsg{
				Text: "机器人WS消息解析错误",
				Data: map[string]any{"digitalId": digitalID, "err": err.Error()},
			})
			continue
		}

		switch frame.Command {
		case wsCommandConst.PING:
			heartbeat.HandleClientPing(client, frame.Timestamp)
		case wsCommandConst.PONG:
			// 服务端协议级 ping 的回执，无需处理
		case wsCommandConst.ACK:
			// 客户端累计确认到 messageId(seq)，删除已投递且已确认的事件
			if err = delivery.Ack(svcCtx.Redis, digitalID, frame.MessageID); err != nil {
				logger.Error(model.LogMsg{
					Text: "处理机器人ACK失败",
					Data: map[string]any{"digitalId": digitalID, "messageId": frame.MessageID, "err": err.Error()},
				})
			}
		case wsCommandConst.CHAT_MESSAGE:
			if frame.Content == nil {
				logger.Error(model.LogMsg{
					Text: "机器人业务帧缺少content",
					Data: map[string]any{"digitalId": digitalID},
				})
				continue
			}
			if err = chat_message.Handle(ctx, svcCtx, userID, *frame.Content); err != nil {
				logger.Error(model.LogMsg{
					Text: "机器人业务帧处理失败",
					Data: map[string]any{"digitalId": digitalID, "type": frame.Content.Data.Type, "err": err.Error()},
				})
			}
		default:
			// 不再静默丢弃：带上具体 command，否则龙虾侧调试时会以为帧发出去了
			logger.Error(model.LogMsg{
				Text: "机器人发来未知命令已忽略",
				Data: map[string]any{"digitalId": digitalID, "command": frame.Command},
			})
		}
	}
}
