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
	"strings"

	"beaver/common/identity"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
)

// DeveloperAuthMiddleware 由 .api 的 `middleware: DeveloperAuth` 声明接线。
// 合并了旧 DeveloperAuthMiddleware（验 Portal JWT）与 RequireDeveloperMiddleware
//（校验身份存在）两段职责：验签得出 UserID 后把结构化身份写进 context，
// 任何一步拿不到用户身份都直接 401。logic 统一通过 identity.UserID(ctx) 读取，
// 不再信任请求头里的 Beaver-User-Id。
type DeveloperAuthMiddleware struct {
	secretKey string
}

func NewDeveloperAuthMiddleware(secretKey string) *DeveloperAuthMiddleware {
	return &DeveloperAuthMiddleware{
		secretKey: secretKey,
	}
}

func (m *DeveloperAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := getTokenFromRequest(r)
		if token == "" {
			http.Error(w, `{"code":401,"msg":"缺少认证令牌"}`, http.StatusUnauthorized)
			return
		}

		claims, err := jwts.ParseToken(token, m.secretKey)
		if err != nil {
			logger := beaverlog.New("developer_auth", r.Context())
			logger.Error(model.LogMsg{Text: "JWT 验证失败", Data: map[string]interface{}{"err": err.Error()}})
			http.Error(w, `{"code":401,"msg":"令牌无效或已过期"}`, http.StatusUnauthorized)
			return
		}
		if claims.UserID == "" {
			http.Error(w, `{"code":401,"msg":"未登录"}`, http.StatusUnauthorized)
			return
		}

		ctx := identity.With(r.Context(), identity.Identity{
			Kind:   identity.KindUser,
			UserID: claims.UserID,
		})
		r = r.WithContext(ctx)
		// 保留旧头仅为兼容潜在的下游读取，logic 已不依赖它。
		r.Header.Set("Beaver-User-Id", claims.UserID)
		next(w, r)
	}
}

func getTokenFromRequest(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	if token := r.Header.Get("Token"); token != "" {
		return token
	}

	return r.URL.Query().Get("token")
}
