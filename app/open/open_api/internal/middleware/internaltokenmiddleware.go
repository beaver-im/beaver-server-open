/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package middleware

import (
	"net/http"

	beaverjwt "github.com/beaver-im/beaver-server-open/middleware/jwt"
)

// InternalTokenMiddleware 由 .api 的 `middleware: InternalToken` 声明接线，
// 是机器面（/open/api/open/machine/v1/*）的 S2S Bearer 验签闸门。
//
// 只认 client_credentials 换来的 HS256 机器票（受众 open:internal），
// 验签通过后按结论重建 X-Client-Id 并把 Principal 注入 context。
type InternalTokenMiddleware struct {
	handle func(http.HandlerFunc) http.HandlerFunc
}

// NewInternalTokenMiddleware 用本面 S2S 密钥与受众构造验签闸门。
func NewInternalTokenMiddleware(secret, audience string) *InternalTokenMiddleware {
	return &InternalTokenMiddleware{handle: beaverjwt.NewS2S(secret, audience)}
}

func (m *InternalTokenMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.handle(next)
}
