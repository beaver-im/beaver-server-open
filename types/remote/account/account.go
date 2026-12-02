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

// A 主体（beaver-server）核心能力 S2S 出入参类型（account 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package account

// 用户类型（UserCreateReq.UserType）：与 A 主体 user 域约定值一致。
const (
	UserTypeNormal  int32 = 1 // 普通用户
	UserTypeBot     int32 = 2 // Bot 机器人（外接/推送机器人），工号前缀 B
	UserTypeDigital int32 = 3 // Agent 数字伙伴（智能体），工号前缀 A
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
		UserIDs []string `json:"userIds,omitempty"`
	}

	DeleteUsersRes struct {
		AffectedCount int64 `json:"affectedCount,omitempty"`
	}
)

// SearchUserApi SearchUser 接口的 Req + Res。
type (
	SearchUserReq struct {
		Keyword string `json:"keyword,omitempty"`
		Type    string `json:"type,omitempty"`
	}

	SearchUserRes struct {
		UserInfo *UserInfo `json:"userInfo,omitempty"`
	}
)

// UpdateUsersApi UpdateUsers 接口的 Req + Res。
type (
	UpdateUsersReq struct {
		UserIDs       []string `json:"userIds,omitempty"`
		PatchNickName *string  `json:"patchNickName,omitempty"`
		PatchEmail    *string  `json:"patchEmail,omitempty"`
		PatchAvatar   *string  `json:"patchAvatar,omitempty"`
		PatchAbstract *string  `json:"patchAbstract,omitempty"`
	}

	UpdateUsersRes struct {
		AffectedCount int64 `json:"affectedCount,omitempty"`
	}
)

// UserCreateApi UserCreate 接口的 Req + Res。
type (
	UserCreateReq struct {
		Phone    string `json:"phone,omitempty"`
		Source   int32  `json:"source,omitempty"`
		Email    string `json:"email,omitempty"`
		NickName string `json:"nickName,omitempty"`
		UserType int32  `json:"userType,omitempty"`
		Abstract string `json:"abstract,omitempty"`
	}

	UserCreateRes struct {
		UserID string `json:"userId,omitempty"`
	}
)

type UserInfo struct {
	UserID    string `json:"userId,omitempty"`
	NickName  string `json:"nickName,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"userType,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// UpdateUsersStatusApi UpdateUsersStatus 接口的 Req + Res（1正常 2禁用 3删除）。
type (
	UpdateUsersStatusReq struct {
		UserIDs []string `json:"userIds,omitempty"`
		Status  int32    `json:"status,omitempty"`
	}

	UpdateUsersStatusRes struct {
		AffectedCount int64 `json:"affectedCount,omitempty"`
	}
)

// UserStatus 取值：与 A 主体 user 表一致。
const (
	UserStatusNormal   int32 = 1
	UserStatusDisabled int32 = 2
	UserStatusDeleted  int32 = 3
)

// UserInfoApi UserInfo 接口的 Req + Res。
type (
	UserInfoReq struct {
		UserID string `json:"userId,omitempty"`
	}

	UserInfoRes struct {
		UserInfo *UserInfo `json:"userInfo,omitempty"`
	}
)

// UserListInfoApi UserListInfo 接口的 Req + Res。
type (
	UserListInfoReq struct {
		UserIDList     []string `json:"userIdList,omitempty"`
		SinceTimestamp int64    `json:"sinceTimestamp,omitempty"`
	}

	UserListInfoRes struct {
		UserInfo map[string]*UserInfo `json:"userInfo,omitempty"`
	}
)

// UserUpdateDisplayApi UserUpdateDisplay 接口的 Req + Res。
type (
	UserUpdateDisplayReq struct {
		UserID   string `json:"userId,omitempty"`
		NickName string `json:"nickName,omitempty"`
		Avatar   string `json:"avatar,omitempty"`
	}

	UserUpdateDisplayRes struct {
		Version int64 `json:"version,omitempty"`
	}
)

// VerifyPasswordApi VerifyPassword 接口的 Req + Res。
//
// 二选一传参：UserID（已知用户，只验密码）或 Account + Type（账号 + 密码，
// 由主站解析账号并返回 UserID）。Res.UserID 仅在 Valid 时有值。
type (
	VerifyPasswordReq struct {
		UserID   string `json:"userId,omitempty"`
		Account  string `json:"account,omitempty"`
		Type     string `json:"type,omitempty"`
		Password string `json:"password,omitempty"`
	}

	VerifyPasswordRes struct {
		Valid    bool   `json:"valid,omitempty"`
		UserID   string `json:"userId,omitempty"`
		NickName string `json:"nickName,omitempty"`
	}
)
