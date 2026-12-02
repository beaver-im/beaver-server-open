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

package relation

import (
	"context"
	"net/http"

	relationtype "github.com/beaver-im/beaver-server-open/types/remote/relation"
)

func GetFriendIdsApi(ctx context.Context, header http.Header, in *relationtype.GetFriendIdsRequest) (*relationtype.GetFriendIdsResponse, error) {
	return Post[relationtype.GetFriendIdsResponse](ctx, "/beaver/api/relation/friend/v1/ids", header, in)
}

func AddGroupMemberApi(ctx context.Context, header http.Header, in *relationtype.AddGroupMemberReq) (*relationtype.AddGroupMemberRes, error) {
	return Post[relationtype.AddGroupMemberRes](ctx, "/beaver/api/relation/group/v1/add_member", header, in)
}

func GetGroupsListByIdsApi(ctx context.Context, header http.Header, in *relationtype.GetGroupsListByIdsReq) (*relationtype.GetGroupsListByIdsRes, error) {
	return Post[relationtype.GetGroupsListByIdsRes](ctx, "/beaver/api/relation/group/v1/list_by_ids", header, in)
}

func GetUserGroupIDsApi(ctx context.Context, header http.Header, in *relationtype.GetUserGroupIDsReq) (*relationtype.GetUserGroupIDsRes, error) {
	return Post[relationtype.GetUserGroupIDsRes](ctx, "/beaver/api/relation/group/v1/ids", header, in)
}

func RemoveGroupMemberApi(ctx context.Context, header http.Header, in *relationtype.RemoveGroupMemberReq) (*relationtype.RemoveGroupMemberRes, error) {
	return Post[relationtype.RemoveGroupMemberRes](ctx, "/beaver/api/relation/group/v1/remove_member", header, in)
}
