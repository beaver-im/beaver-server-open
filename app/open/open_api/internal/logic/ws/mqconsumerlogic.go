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
	"fmt"
	"time"

	"github.com/beaver-im/beaver-server-open/common/const/mqwsconst"
	"github.com/beaver-im/beaver-server-open/common/wsEnum/wsCommandConst"
	"github.com/beaver-im/beaver-server-open/common/wsEnum/wsTypeConst"
	"github.com/beaver-im/beaver-server-open/core/corerocketmq"
	type_struct "github.com/beaver-im/beaver-server-open/types/ws/types"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	ws_conn "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/conn"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
)

// MqConsumerLogic 消费 IM 事件，持久化到待投递队列并推送给机器人长连接。
//
// 事件由 chat_rpc 在消息落库后投递到 TopicRealtimeBot，payload 形如：
//
//	{
//	  "targetId":       "<digitalId>",              // 路由键：机器人的 IM 用户 ID
//	  "command":        "CHAT_MESSAGE",
//	  "type":           "im.message.receive",     // 事件类型
//	  "conversationId": "private_a_b",
//	  "body":           { ... }                   // 事件体（sender_id / content / ...）
//	}
type MqConsumerLogic struct {
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMqConsumerLogic(svcCtx *svc.ServiceContext) *MqConsumerLogic {
	return &MqConsumerLogic{
		svcCtx: svcCtx,
		logger: beaverlog.New("open_ws_mq_consumer", context.Background()),
	}
}

func payloadString(payload map[string]interface{}, key string) (string, error) {
	v, ok := payload[key]
	if !ok || v == nil {
		return "", fmt.Errorf("缺少字段 %s", key)
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("字段 %s 无效", key)
	}
	return s, nil
}

// StartConsumer 启动机器人事件消费者。
//
// 广播模式：每个 open_api 实例都消费，谁持有该机器人的连接谁推送。
func (l *MqConsumerLogic) StartConsumer() error {
	mqClient := l.svcCtx.RocketMQ
	if mqClient == nil {
		l.logger.Error(model.LogMsg{Text: "RocketMQ客户端未初始化"})
		return nil
	}

	handler := func(msg *corerocketmq.Message) error {
		targetID, err := payloadString(msg.Payload, "targetId")
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "机器人事件缺少路由字段", Data: map[string]any{"field": "targetId", "err": err.Error()}})
			return nil
		}

		command, err := payloadString(msg.Payload, "command")
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "机器人事件缺少字段", Data: map[string]any{"field": "command", "err": err.Error()}})
			return nil
		}
		eventType, err := payloadString(msg.Payload, "type")
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "机器人事件缺少字段", Data: map[string]any{"field": "type", "err": err.Error()}})
			return nil
		}

		conversationID := ""
		if v, ok := msg.Payload["conversationId"]; ok && v != nil {
			if s, ok := v.(string); ok {
				conversationID = s
			}
		}

		body, ok := msg.Payload["body"]
		if !ok || body == nil {
			l.logger.Error(model.LogMsg{Text: "机器人事件缺少body", Data: map[string]any{"digitalId": targetID}})
			return nil
		}
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "序列化机器人事件body失败", Data: map[string]any{"digitalId": targetID, "err": err.Error()}})
			return err
		}

		// event_id 来自标准事件信封（与业务消息 ID 一致），用于广播消费多实例去重
		eventID := ""
		if bodyMap, ok := body.(map[string]interface{}); ok {
			if v, ok := bodyMap["event_id"].(string); ok {
				eventID = v
			}
		}

		content := type_struct.WsContent{
			Timestamp: time.Now().UnixMilli(),
			Data: type_struct.WsData{
				// type 承载事件类型（im.message.receive / im.message.receive.group_at）
				Type:           wsTypeConst.Type(eventType),
				ConversationID: conversationID,
				Body:           bodyBytes,
			},
		}

		// 1. 事件先持久化到 Redis 待投递队列（幂等），离线不再丢弃
		seq, _, err := delivery.Enqueue(l.svcCtx.Redis, targetID, eventID, wsCommandConst.Command(command), content)
		if err != nil {
			l.logger.Error(model.LogMsg{
				Text: "机器人事件入队失败",
				Data: map[string]any{"digitalId": targetID, "eventId": eventID, "err": err.Error()},
			})
			return err // 交还 MQ 重试（入队幂等）
		}
		if seq == 0 {
			return nil // 重复事件，已入队过
		}

		// 2. 若本机持有该机器人连接，按游标推送未确认事件；离线则留在队列等待重连补推
		ws_conn.PushPending(targetID, l.svcCtx.Redis)
		return nil
	}

	err := mqClient.RegisterConsumer(
		mqwsconst.GroupRealtimeBot,
		l.svcCtx.Config.RocketMQ.Addr,
		mqwsconst.TopicRealtimeBot,
		true, // 广播模式：每个实例都消费，才能推送到本机持有的连接
		handler,
	)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "启动机器人事件消费者失败", Data: map[string]any{"err": err.Error()}})
		return err
	}

	// 启动 webhook 回调投递器（与长连接互补，服务无长连接的 external 智能体）
	l.StartCallbackDispatcher()

	l.logger.Info(model.LogMsg{Text: "机器人事件消费者启动成功"})
	return nil
}
