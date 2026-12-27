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
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/conn"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	ws_response "github.com/beaver-im/beaver-server-open/types/ws/response"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
)

const (
	callbackScanPeriod = 10 * time.Second
	callbackTimeout    = 10 * time.Second
)

var callbackHTTPClient = &http.Client{Timeout: callbackTimeout}

// StartCallbackDispatcher 启动 webhook 回调投递器。
//
// 与长连接互补：external 智能体若配置了 ExternalConfig.CallbackURL 且当前无 WS 连接
// （例如 serverless / 无法维持长连接），服务端按序把 pending 事件 POST 到回调地址，
// 2xx 视为成功并按游标累计确认；失败则保留在队列，下一轮扫描重试。
// 长连接在线时让位于 WS 通道，避免同一事件双投。
func (l *MqConsumerLogic) StartCallbackDispatcher() {
	go func() {
		ticker := time.NewTicker(callbackScanPeriod)
		defer ticker.Stop()
		for range ticker.C {
			l.sweepCallbacks()
		}
	}()
}

func (l *MqConsumerLogic) sweepCallbacks() {
	digits, err := delivery.PendingDigitals(l.svcCtx.Redis)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "扫描待回调数字伙伴失败", Data: map[string]any{"err": err.Error()}})
		return
	}
	for _, digitalID := range digits {
		// 长连接在线时由 WS 通道负责投递；离线时才走 webhook
		if conn.IsOnline(digitalID) {
			continue
		}
		l.drainCallback(digitalID)
	}
}

func (l *MqConsumerLogic) drainCallback(digitalID string) {
	var ch digitalmodels.OpenDigitalChannelConfig
	if err := l.svcCtx.DB.Where("digital_id = ?", digitalID).First(&ch).Error; err != nil ||
		ch.ExternalConfig == nil || ch.ExternalConfig.CallbackURL == "" {
		return // 未配置回调地址：留给长连接重连时补推
	}
	ec := ch.ExternalConfig

	frames, err := delivery.PendingAfter(l.svcCtx.Redis, digitalID, 0, delivery.MaxReplay)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "拉取待回调事件失败", Data: map[string]any{"digitalId": digitalID, "err": err.Error()}})
		return
	}

	for _, f := range frames {
		var resp ws_response.Response
		if err := json.Unmarshal(f.Bytes, &resp); err != nil {
			continue
		}
		body := resp.Content.Data.Body
		if len(body) == 0 {
			continue
		}

		ts := time.Now().UnixMilli()
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, ec.CallbackURL, bytes.NewReader(body))
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "构造回调请求失败", Data: map[string]any{"digitalId": digitalID, "err": err.Error()}})
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Beaver-Timestamp", strconv.FormatInt(ts, 10))
		req.Header.Set("X-Beaver-Sign", signCallback(ec.CallbackSecret, ts, body))
		req.Header.Set("X-Beaver-Delivery-Id", resp.MessageID)

		httpResp, err := callbackHTTPClient.Do(req)
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "回调投递失败", Data: map[string]any{"digitalId": digitalID, "seq": f.Seq, "err": err.Error()}})
			return // 保留队列，下轮重试
		}
		_ = httpResp.Body.Close()
		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			l.logger.Error(model.LogMsg{
				Text: "回调返回非成功状态",
				Data: map[string]any{"digitalId": digitalID, "seq": f.Seq, "status": httpResp.StatusCode},
			})
			return // 按序投递：失败即停，等下轮重试
		}
		if err := delivery.Ack(l.svcCtx.Redis, digitalID, resp.MessageID); err != nil {
			l.logger.Error(model.LogMsg{Text: "回调成功后确认事件失败", Data: map[string]any{"digitalId": digitalID, "seq": f.Seq, "err": err.Error()}})
			return
		}
	}
}

// signCallback 计算 webhook 签名：HMAC-SHA256(secret, timestamp + "\n" + body)，Base64 编码。
// 与群机器人 botsend 的签名约定一致，但把 body 纳入签名以防篡改。
func signCallback(secret string, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("\n"))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
