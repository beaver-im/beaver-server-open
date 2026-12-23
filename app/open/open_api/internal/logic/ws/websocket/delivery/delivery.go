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

// Package delivery 实现 external 智能体长连接的可靠投递：
//
// 设计对标飞书/钉钉长连接，核心是「服务端持久化事件 + 客户端累计 ACK + 重连按游标补推」：
//
//  1. 事件由 chat_rpc 落库后投递到 TopicRealtimeBot，本服务按 digitalID 分配单调递增的
//     传输层游标 seq（与业务 event_id 解耦），把完整 WS 帧落到 Redis ZSET（score=seq）。
//  2. 客户端收到业务帧后回 ACK { command: "ACK", messageId: "<seq>" }，服务端执行累计
//     确认，删除 ZSET 中 seq <= 确认游标的所有事件。
//  3. 重连时客户端带 lastEventId=<最后处理的 seq>，服务端注册连接后按 seq > lastEventId
//     顺序补推未确认事件；因此「离线」不再等于「丢消息」。
//
// 为什么用 Redis 而不是进程内存：open_api 多实例广播消费同一条 MQ 事件，连接可能落在任意
// 实例上；Redis 作为共享的待投递缓冲，保证任一实例都能为该 digitalID 补推未确认事件。
package delivery

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/beaver-im/beaver-server-open/common/wsEnum/wsCommandConst"
	ws_response "github.com/beaver-im/beaver-server-open/types/ws/response"
	type_struct "github.com/beaver-im/beaver-server-open/types/ws/types"
	"github.com/go-redis/redis"
)

const (
	seqKeyPrefix       = "open:ws:seq:"          // string：每个 digitalID 的单调游标计数器
	pendingKeyPrefix   = "open:ws:pending:"      // zset：score=seq，member=完整 WS 帧 JSON
	dedupKeyPrefix     = "open:ws:dedup:"        // string：事件去重锁，防广播消费多实例重复入队
	pendingDigitalsKey = "open:ws:pending_digits" // set：存在待投递事件的 digitalID，供回调扫描

	pendingTTL = 7 * 24 * time.Hour // 待投递事件最长保留 7 天
	dedupTTL   = 7 * 24 * time.Hour // 去重锁与待投递窗口等长

	// MaxReplay 单次补推/在线推送的帧数上限，避免异常客户端被历史积压淹没。
	// 取「最新」的 N 条，配合客户端幂等与游标，允许在极端积压下跳过最老事件。
	MaxReplay = 500
)

// Frame 一条待投递帧：Seq 为传输层单调游标，Bytes 为可直接写出的完整 WS 帧 JSON。
type Frame struct {
	Seq   int64
	Bytes []byte
}

func seqKey(digitalID string) string     { return seqKeyPrefix + digitalID }
func pendingKey(digitalID string) string { return pendingKeyPrefix + digitalID }
func dedupKey(digitalID, eventID string) string {
	return dedupKeyPrefix + digitalID + ":" + eventID
}

// PendingDigitals 返回当前存在待投递事件的 digitalID 列表（供 webhook 回调扫描）。
func PendingDigitals(rdb *redis.Client) ([]string, error) {
	if rdb == nil {
		return nil, fmt.Errorf("redis 未初始化")
	}
	return rdb.SMembers(pendingDigitalsKey).Result()
}

// ParseCursor 把 lastEventId / ACK messageId 解析为 seq；非法或空值返回 0。
func ParseCursor(id string) int64 {
	if id == "" {
		return 0
	}
	seq, err := strconv.ParseInt(id, 10, 64)
	if err != nil || seq < 0 {
		return 0
	}
	return seq
}

// Enqueue 幂等写入一条待投递事件，返回分配的 seq 与序列化后的完整帧。
//
// 多实例广播消费同一条 MQ 事件时，只有抢到 dedup 锁的实例会分配 seq 并落 ZSET；
// 其余实例返回 (0, nil, nil)，调用方直接跳过即可。在线推送由「谁持有连接谁拉 pending」
// 统一完成，从而避免同一事件被多个实例重复写进同一条连接。
func Enqueue(
	rdb *redis.Client,
	digitalID, eventID string,
	command wsCommandConst.Command,
	content type_struct.WsContent,
) (int64, []byte, error) {
	if rdb == nil {
		return 0, nil, fmt.Errorf("redis 未初始化")
	}
	if eventID == "" {
		// 无 event_id 时用 body 内容哈希兜底去重
		sum := sha256.Sum256(content.Data.Body)
		eventID = hex.EncodeToString(sum[:])
	}

	ok, err := rdb.SetNX(dedupKey(digitalID, eventID), "1", dedupTTL).Result()
	if err != nil {
		return 0, nil, err
	}
	if !ok {
		return 0, nil, nil // 已入队过
	}

	seq, err := rdb.Incr(seqKey(digitalID)).Result()
	if err != nil {
		_ = rdb.Del(dedupKey(digitalID, eventID)).Err()
		return 0, nil, err
	}

	cursor := strconv.FormatInt(seq, 10)
	content.MessageID = cursor
	frame, err := json.Marshal(ws_response.Response{
		Code:       0,
		Command:    command,
		Content:    content,
		MessageID:  cursor,
		ServerTime: time.Now().Unix(),
	})
	if err != nil {
		_ = rdb.Del(dedupKey(digitalID, eventID)).Err()
		return 0, nil, err
	}

	pipe := rdb.Pipeline()
	pipe.ZAdd(pendingKey(digitalID), redis.Z{Score: float64(seq), Member: string(frame)})
	pipe.Expire(pendingKey(digitalID), pendingTTL)
	pipe.SAdd(pendingDigitalsKey, digitalID)
	if _, err = pipe.Exec(); err != nil {
		// 入队失败则释放去重锁，允许 MQ 重试
		_ = rdb.Del(dedupKey(digitalID, eventID)).Err()
		return 0, nil, err
	}
	return seq, frame, nil
}

// Ack 累计确认：删除 seq <= cursor 的所有待投递事件；队列清空时从扫描集合摘除。
// messageId 非数字时忽略（异常/旧版 ACK 帧不应破坏队列）。
func Ack(rdb *redis.Client, digitalID, messageID string) error {
	if rdb == nil || messageID == "" {
		return nil
	}
	seq := ParseCursor(messageID)
	if seq <= 0 {
		return nil
	}
	if err := rdb.ZRemRangeByScore(pendingKey(digitalID), "-inf", strconv.FormatInt(seq, 10)).Err(); err != nil {
		return err
	}
	// 队列已空则摘除扫描集合条目，避免空 digitalID 长期堆积
	if n, err := rdb.ZCard(pendingKey(digitalID)).Result(); err == nil && n == 0 {
		_ = rdb.SRem(pendingDigitalsKey, digitalID).Err()
	}
	return nil
}

// PendingAfter 读取 seq > after 的待投递事件，按 seq 升序，最多 limit 条。
func PendingAfter(rdb *redis.Client, digitalID string, after int64, limit int) ([]Frame, error) {
	if rdb == nil {
		return nil, fmt.Errorf("redis 未初始化")
	}
	if limit <= 0 {
		limit = MaxReplay
	}
	members, err := rdb.ZRangeByScore(pendingKey(digitalID), redis.ZRangeBy{
		Min: fmt.Sprintf("(%d", after),
		Max: "+inf",
	}).Result()
	if err != nil {
		return nil, err
	}
	// 积压超限时取最新 limit 条
	if len(members) > limit {
		members = members[len(members)-limit:]
	}
	frames := make([]Frame, 0, len(members))
	for _, m := range members {
		var resp ws_response.Response
		if err := json.Unmarshal([]byte(m), &resp); err != nil {
			continue
		}
		seq := ParseCursor(resp.MessageID)
		if seq > after {
			frames = append(frames, Frame{Seq: seq, Bytes: []byte(m)})
		}
	}
	return frames, nil
}
