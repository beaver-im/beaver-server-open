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

// A 主体（beaver-server）核心能力 S2S 出入参类型（relation 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

// AddGroupMemberApi AddGroupMember 接口的 Req + Res。
type (
	AddGroupMemberReq struct {
		GroupId    string `json:"group_id,omitempty"`
		UserId     string `json:"user_id,omitempty"`
		OperatedBy string `json:"operated_by,omitempty"`
	}

	AddGroupMemberRes struct {
		Added         bool  `json:"added,omitempty"`
		MemberVersion int64 `json:"member_version,omitempty"`
	}
)

// GetFriendIdsApi GetFriendIds 接口的 Req + Res。
type (
	GetFriendIdsRequest struct {
		UserID string `json:"UserID,omitempty"`
	}

	GetFriendIdsResponse struct {
		FriendIds []string `json:"friend_ids,omitempty"`
	}
)

// GetGroupsListByIdsApi GetGroupsListByIds 接口的 Req + Res。
type (
	GetGroupsListByIdsReq struct {
		GroupIDs []string `json:"groupIDs,omitempty"`
		Since    int64    `json:"since,omitempty"`
	}

	GetGroupsListByIdsRes struct {
		Groups []*GroupListById `json:"groups,omitempty"`
	}
)

// GetUserGroupIDsApi GetUserGroupIDs 接口的 Req + Res。
type (
	GetUserGroupIDsReq struct {
		UserID string `json:"userID,omitempty"`
	}

	GetUserGroupIDsRes struct {
		GroupIDs []string `json:"groupIDs,omitempty"`
	}
)

type GroupListById struct {
	GroupID     string `json:"groupID,omitempty"`
	Name        string `json:"name,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Description string `json:"description,omitempty"`
	Version     int64  `json:"version,omitempty"`
	CreatedAt   int64  `json:"createdAt,omitempty"`
	UpdatedAt   int64  `json:"updatedAt,omitempty"`
}

// RemoveGroupMemberApi RemoveGroupMember 接口的 Req + Res。
type (
	RemoveGroupMemberReq struct {
		GroupId    string `json:"group_id,omitempty"`
		UserId     string `json:"user_id,omitempty"`
		OperatedBy string `json:"operated_by,omitempty"`
		Kick       bool   `json:"kick,omitempty"`
	}

	RemoveGroupMemberRes struct {
		MemberVersion int64 `json:"member_version,omitempty"`
	}
)
