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
 *
 * beaver-server-header-v1
 */

package account

import (
	"context"
	"net/http"

	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
)

func UserListInfoApi(ctx context.Context, header http.Header, in *accounttype.UserListInfoReq) (*accounttype.UserListInfoRes, error) {
	return Post[accounttype.UserListInfoRes](ctx, "/beaver/api/account/user/v1/list_info", header, in)
}

func UserInfoApi(ctx context.Context, header http.Header, in *accounttype.UserInfoReq) (*accounttype.UserInfoRes, error) {
	return Post[accounttype.UserInfoRes](ctx, "/beaver/api/account/user/v1/info", header, in)
}

func SearchUserApi(ctx context.Context, header http.Header, in *accounttype.SearchUserReq) (*accounttype.SearchUserRes, error) {
	return Post[accounttype.SearchUserRes](ctx, "/beaver/api/account/user/v1/search", header, in)
}

func DeleteUsersApi(ctx context.Context, header http.Header, in *accounttype.DeleteUsersReq) (*accounttype.DeleteUsersRes, error) {
	return Post[accounttype.DeleteUsersRes](ctx, "/beaver/api/account/user/v1/delete", header, in)
}

func UpdateUsersApi(ctx context.Context, header http.Header, in *accounttype.UpdateUsersReq) (*accounttype.UpdateUsersRes, error) {
	return Post[accounttype.UpdateUsersRes](ctx, "/beaver/api/account/user/v1/update", header, in)
}

func UpdateUsersStatusApi(ctx context.Context, header http.Header, in *accounttype.UpdateUsersStatusReq) (*accounttype.UpdateUsersStatusRes, error) {
	return Post[accounttype.UpdateUsersStatusRes](ctx, "/beaver/api/account/user/v1/update_status", header, in)
}

func UserUpdateDisplayApi(ctx context.Context, header http.Header, in *accounttype.UserUpdateDisplayReq) (*accounttype.UserUpdateDisplayRes, error) {
	return Post[accounttype.UserUpdateDisplayRes](ctx, "/beaver/api/account/user/v1/update_display", header, in)
}

func VerifyPasswordApi(ctx context.Context, header http.Header, in *accounttype.VerifyPasswordReq) (*accounttype.VerifyPasswordRes, error) {
	return Post[accounttype.VerifyPasswordRes](ctx, "/beaver/api/account/auth/v1/verify_password", header, in)
}

func UserCreateApi(ctx context.Context, header http.Header, in *accounttype.UserCreateReq) (*accounttype.UserCreateRes, error) {
	return Post[accounttype.UserCreateRes](ctx, "/beaver/api/account/user/v1/create", header, in)
}
