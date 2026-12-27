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

// Package auth 本仓 → 鉴权中心（auth_api）的 S2S 出站客户端。
//
// 结构对齐 remote/account：Init 灌入出站身份，域名与凭据来自 RemoteProxy.auth
// → commonconfig.BeaverAuthUrl/BeaverAuthSecret；换票走 auth_api 自带的
// POST /beaver/api/auth/auth_public/v1/issue（client_credentials），缓存挂在 client 上。
// 业务侧直接调包函数 IssueTicketApi / RevokeSessionApi，不在 logic 里拼 URL 或取票。
//
// Req/Res 在 types/remote/auth，本包不依赖 auth_api 模块。
package auth

import (
	"sync"
	"time"
)

var client *Client

// Init 装配出站身份（client_id = 本服务 Name 短名）。
func Init(clientID string) {
	client = &Client{clientID: clientID}
}

type Client struct {
	clientID string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}
