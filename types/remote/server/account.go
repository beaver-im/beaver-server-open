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

// A 主体（beaver-server）核心能力 S2S 出入参类型（account 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

// 用户类型（UserCreateReq.UserType）：与 A 主体 user 域约定值一致。
const (
	UserTypeNormal  int32 = 1 // 普通用户
	UserTypeBot     int32 = 2 // 推送机器人
	UserTypeDigital int32 = 3 // 数字伙伴
)

// 注册来源（UserCreateReq.Source）：与 A 主体 user 域约定值一致。
const (
	SourcePhone int32 = 1 // 手机号
	SourceEmail int32 = 2 // 邮箱
	SourceGroup int32 = 3 // 群内创建
)

// DeleteUsersApi DeleteUsers 接口的 Req + Res。
type (
	DeleteUsersReq struct {
		UserIds []string `json:"user_ids,omitempty"`
	}

	DeleteUsersRes struct {
		AffectedCount int64 `json:"affected_count,omitempty"`
	}
)

// SearchUserApi SearchUser 接口的 Req + Res。
type (
	SearchUserReq struct {
		Keyword string `json:"keyword,omitempty"`
		Type    string `json:"type,omitempty"`
	}

	SearchUserRes struct {
		UserInfo *UserInfo `json:"user_info,omitempty"`
	}
)

// UpdateUsersApi UpdateUsers 接口的 Req + Res。
type (
	UpdateUsersReq struct {
		UserIds       []string `json:"user_ids,omitempty"`
		PatchNickName *string  `json:"patch_nick_name,omitempty"`
		PatchEmail    *string  `json:"patch_email,omitempty"`
		PatchAvatar   *string  `json:"patch_avatar,omitempty"`
		PatchAbstract *string  `json:"patch_abstract,omitempty"`
	}

	UpdateUsersRes struct {
		AffectedCount int64 `json:"affected_count,omitempty"`
	}
)

// UserCreateApi UserCreate 接口的 Req + Res。
type (
	UserCreateReq struct {
		Phone    string `json:"phone,omitempty"`
		Source   int32  `json:"source,omitempty"`
		Email    string `json:"email,omitempty"`
		NickName string `json:"nick_name,omitempty"`
		UserType int32  `json:"user_type,omitempty"`
		Abstract string `json:"abstract,omitempty"`
	}

	UserCreateRes struct {
		UserID string `json:"userID,omitempty"`
	}
)

type UserInfo struct {
	UserId    string `json:"user_id,omitempty"`
	NickName  string `json:"nick_name,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"user_type,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// UserInfoApi UserInfo 接口的 Req + Res。
type (
	UserInfoReq struct {
		UserID string `json:"userID,omitempty"`
	}

	UserInfoRes struct {
		UserInfo *UserInfo `json:"user_info,omitempty"`
	}
)

// UserListInfoApi UserListInfo 接口的 Req + Res。
type (
	UserListInfoReq struct {
		UserIdList     []string `json:"user_id_list,omitempty"`
		SinceTimestamp int64    `json:"since_timestamp,omitempty"`
	}

	UserListInfoRes struct {
		UserInfo map[string]*UserInfo `json:"user_info,omitempty"`
	}
)

// UserUpdateDisplayApi UserUpdateDisplay 接口的 Req + Res。
type (
	UserUpdateDisplayReq struct {
		UserId   string `json:"user_id,omitempty"`
		NickName string `json:"nick_name,omitempty"`
		Avatar   string `json:"avatar,omitempty"`
	}

	UserUpdateDisplayRes struct {
		Version int64 `json:"version,omitempty"`
	}
)

// VerifyPasswordApi VerifyPassword 接口的 Req + Res。
type (
	VerifyPasswordReq struct {
		UserId   string `json:"user_id,omitempty"`
		Password string `json:"password,omitempty"`
	}

	VerifyPasswordRes struct {
		Valid bool `json:"valid,omitempty"`
	}
)
