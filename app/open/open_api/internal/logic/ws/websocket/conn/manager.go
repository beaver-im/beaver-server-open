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
	"sync"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws/websocket/delivery"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	"github.com/go-redis/redis"
)

var logger = beaverlog.New("open_ws_conn")

// BotOnlineWsMap 数字伙伴连接注册表，key: digitalID（= OpenDigital.DigitalID = IM 用户 ID）
//
// 刻意与用户侧 ws_api 的 UserOnlineWsMap 完全分离，原因：
//  1. 机器人不是「在线用户」，混入会污染 coreonline 在线态与后台在线统计
//  2. 用户侧推送是 O(N) 全表扫描，混入只会放大开销
//
// 索引直接用 digitalID 而非前缀匹配，命中是 O(1)。
var (
	BotOnlineWsMap = make(map[string]*BotWsInfo)
	BotWsMapMutex  sync.RWMutex
)

// BotWsInfo 单个机器人持有的连接集合
type BotWsInfo struct {
	WsClientMap map[string]*Client // key: conn.RemoteAddr().String()
}

// Register 注册一条机器人连接。
// 同一机器人重复建连时踢掉旧连接（一个机器人实例一条连接），返回被踢掉的数量。
func Register(digitalID string, client *Client) int {
	BotWsMapMutex.Lock()
	defer BotWsMapMutex.Unlock()

	addr := client.Conn.RemoteAddr().String()
	kicked := 0

	info, ok := BotOnlineWsMap[digitalID]
	if !ok {
		BotOnlineWsMap[digitalID] = &BotWsInfo{
			WsClientMap: map[string]*Client{addr: client},
		}
		return 0
	}

	for oldAddr, oldClient := range info.WsClientMap {
		if oldAddr == addr {
			continue
		}
		logger.Info(model.LogMsg{
			Text: "机器人重复建连关闭旧连接",
			Data: map[string]any{"digitalId": digitalID, "oldAddr": oldAddr},
		})
		_ = oldClient.Conn.Close()
		delete(info.WsClientMap, oldAddr)
		kicked++
	}
	info.WsClientMap[addr] = client
	return kicked
}

// Unregister 注销一条机器人连接；连接全部断开时删除该机器人的条目。
func Unregister(digitalID, addr string) {
	BotWsMapMutex.Lock()
	defer BotWsMapMutex.Unlock()

	info, ok := BotOnlineWsMap[digitalID]
	if !ok {
		return
	}
	delete(info.WsClientMap, addr)
	if len(info.WsClientMap) == 0 {
		delete(BotOnlineWsMap, digitalID)
	}
}

// IsOnline 判断数字伙伴当前是否有活跃连接（webhook 回调据此让位于长连接通道）。
func IsOnline(digitalID string) bool {
	BotWsMapMutex.RLock()
	defer BotWsMapMutex.RUnlock()

	info, ok := BotOnlineWsMap[digitalID]
	return ok && len(info.WsClientMap) > 0
}

// PushPending 把该数字伙伴未确认的待投递事件按 seq 顺序推送到本机持有的所有活跃连接。
//
// 这是可靠投递的统一下发入口：MQ 事件入队后、以及重连注册后都调用它。
// 先在读锁下收集目标连接并释放锁，再逐连接拉取 pending 并推送，避免在锁内做 Redis/WS IO。
// 离线时（无连接）不消费 pending，事件留在 Redis 等待重连补推。
func PushPending(digitalID string, rdb *redis.Client) {
	BotWsMapMutex.RLock()
	var targets []*Client
	if info, ok := BotOnlineWsMap[digitalID]; ok {
		for _, client := range info.WsClientMap {
			targets = append(targets, client)
		}
	}
	BotWsMapMutex.RUnlock()

	for _, client := range targets {
		frames, err := delivery.PendingAfter(rdb, digitalID, client.LastSentSeq(), delivery.MaxReplay)
		if err != nil {
			logger.Error(model.LogMsg{
				Text: "拉取机器人待投递事件失败",
				Data: map[string]any{"digitalId": digitalID, "err": err.Error()},
			})
			continue
		}
		if len(frames) == 0 {
			continue
		}
		client.SendDeliveryFrames(frames, logger, digitalID)
	}
}
