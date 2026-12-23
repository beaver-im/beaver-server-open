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

package auth

import (
	"context"

	remotetype "github.com/beaver-im/beaver-server-open/types/remote/auth"
)

// IssueTicketApi 签发外部票并注册会话（全系统唯一签发口，登录服务调用）。
func IssueTicketApi(ctx context.Context, req remotetype.IssueTicketReq) (*remotetype.IssueTicketRes, error) {
	return Post[remotetype.IssueTicketRes](ctx,
		"/beaver/api/auth/session/v1/issue_ticket", nil, req)
}

// RevokeSessionApi 作废会话（登出/凭证变更时调用）。
func RevokeSessionApi(ctx context.Context, req remotetype.RevokeSessionReq) error {
	_, err := Post[remotetype.RevokeSessionRes](ctx,
		"/beaver/api/auth/session/v1/revoke", nil, req)
	return err
}
