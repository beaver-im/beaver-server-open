/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package auth

import (
	"context"

	remotetype "github.com/beaver-im/beaver-server-open/types/remote/auth"
)

// RegisterSessionApi 注册会话（登录成功后由登录服务调用）。
func RegisterSessionApi(ctx context.Context, req remotetype.RegisterSessionReq) error {
	_, err := Post[remotetype.RegisterSessionRes](ctx,
		"/beaver/api/auth/session/v1/register", nil, req)
	return err
}

// RevokeSessionApi 作废会话（登出/凭证变更时调用）。
func RevokeSessionApi(ctx context.Context, req remotetype.RevokeSessionReq) error {
	_, err := Post[remotetype.RevokeSessionRes](ctx,
		"/beaver/api/auth/session/v1/revoke", nil, req)
	return err
}
