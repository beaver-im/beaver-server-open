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

import "net/http"

// OauthSecretAuthMiddleware 由 .api 的 `middleware: OauthSecretAuth` 声明接线。
// 应用级接口由第三方应用凭 Oauth-Id / Oauth-Secret 两个头调用，这里只做非空闸门，
// 真实凭据校验留给各 logic；缺任一头直接 401，通过后直接放行，不写入用户身份。
type OauthSecretAuthMiddleware struct{}

func NewOauthSecretAuthMiddleware() *OauthSecretAuthMiddleware {
	return &OauthSecretAuthMiddleware{}
}

func (m *OauthSecretAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Oauth-Id") == "" || r.Header.Get("Oauth-Secret") == "" {
			http.Error(w, `{"code":401,"msg":"缺少 Oauth-Id / Oauth-Secret"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
