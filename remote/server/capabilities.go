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

// Beaver（RemoteProxy.Beaver / gateway_api）核心能力 S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /api/... 正常业务路由，
// 信封 result 解成 servertype 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package server

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

func UserListInfoApi(ctx context.Context, header http.Header, in *servertype.UserListInfoReq) (*servertype.UserListInfoRes, error) {
	return Post[servertype.UserListInfoRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/list_info", header, in)
}

func InitializeConversationApi(ctx context.Context, header http.Header, in *servertype.InitializeConversationReq) (*servertype.InitializeConversationRes, error) {
	return Post[servertype.InitializeConversationRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/initialize_conversation", header, in)
}

func SendNotificationMessageApi(ctx context.Context, header http.Header, in *servertype.SendNotificationMessageReq) (*servertype.SendNotificationMessageRes, error) {
	return Post[servertype.SendNotificationMessageRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/send_notification_message", header, in)
}

func PushEventApi(ctx context.Context, header http.Header, in *servertype.PushEventReq) (*servertype.PushEventRes, error) {
	return Post[servertype.PushEventRes](ctx, commonconfig.BeaverNotificationUrl+"/beaver/api/notification/push/v1/push_event", header, in)
}

func GetFriendIdsApi(ctx context.Context, header http.Header, in *servertype.GetFriendIdsRequest) (*servertype.GetFriendIdsResponse, error) {
	return Post[servertype.GetFriendIdsResponse](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/ids", header, in)
}

// UserInfo A 主体用户信息查询（按 userID 查任意用户，机器面）。
//
// 走 machine/v1/info 而不是 user/profile/v1/user_info：后者是用户面自助接口，
// UserID 取自网关注入的 Beaver-User-Id 头、且只允许 GET，机器票调用会 405。
func UserInfoApi(ctx context.Context, header http.Header, in *servertype.UserInfoReq) (*servertype.UserInfoRes, error) {
	return Post[servertype.UserInfoRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/info", header, in)
}

// SendMsg A 主体消息发送（通话挂断后往会话投递通话消息）。
func SendMsgApi(ctx context.Context, header http.Header, in *servertype.SendMsgReq) (*servertype.SendMsgRes, error) {
	return Post[servertype.SendMsgRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/send", header, in)
}

// SearchUser A 主体用户搜索。
func SearchUserApi(ctx context.Context, header http.Header, in *servertype.SearchUserReq) (*servertype.SearchUserRes, error) {
	return Post[servertype.SearchUserRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/search", header, in)
}

// DeleteUsers A 主体删除用户。
func DeleteUsersApi(ctx context.Context, header http.Header, in *servertype.DeleteUsersReq) (*servertype.DeleteUsersRes, error) {
	return Post[servertype.DeleteUsersRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/delete", header, in)
}

// UpdateUsers A 主体更新用户。
func UpdateUsersApi(ctx context.Context, header http.Header, in *servertype.UpdateUsersReq) (*servertype.UpdateUsersRes, error) {
	return Post[servertype.UpdateUsersRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update", header, in)
}

// UpdateUsersStatus A 主体更新用户状态（1正常 2禁用 3删除）。
func UpdateUsersStatusApi(ctx context.Context, header http.Header, in *servertype.UpdateUsersStatusReq) (*servertype.UpdateUsersStatusRes, error) {
	return Post[servertype.UpdateUsersStatusRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update_status", header, in)
}

// UserUpdateDisplay A 主体更新用户展示信息。
func UserUpdateDisplayApi(ctx context.Context, header http.Header, in *servertype.UserUpdateDisplayReq) (*servertype.UserUpdateDisplayRes, error) {
	return Post[servertype.UserUpdateDisplayRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/update_display", header, in)
}

// GetChatMessage A 主体取单条消息。
func GetChatMessageApi(ctx context.Context, header http.Header, in *servertype.GetChatMessageReq) (*servertype.GetChatMessageRes, error) {
	return Post[servertype.GetChatMessageRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/get_message", header, in)
}

// AddGroupMember A 主体群加人。
func AddGroupMemberApi(ctx context.Context, header http.Header, in *servertype.AddGroupMemberReq) (*servertype.AddGroupMemberRes, error) {
	return Post[servertype.AddGroupMemberRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/add_member", header, in)
}

// GetGroupsListByIds A 主体按 ID 批量取群。
func GetGroupsListByIdsApi(ctx context.Context, header http.Header, in *servertype.GetGroupsListByIdsReq) (*servertype.GetGroupsListByIdsRes, error) {
	return Post[servertype.GetGroupsListByIdsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/list_by_ids", header, in)
}

// GetUserGroupIDs A 主体取用户群 ID 列表。
func GetUserGroupIDsApi(ctx context.Context, header http.Header, in *servertype.GetUserGroupIDsReq) (*servertype.GetUserGroupIDsRes, error) {
	return Post[servertype.GetUserGroupIDsRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/ids", header, in)
}

// RemoveGroupMember A 主体群踢人。
func RemoveGroupMemberApi(ctx context.Context, header http.Header, in *servertype.RemoveGroupMemberReq) (*servertype.RemoveGroupMemberRes, error) {
	return Post[servertype.RemoveGroupMemberRes](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/group/v1/remove_member", header, in)
}

// VerifyPassword A 主体密码校验。
func VerifyPasswordApi(ctx context.Context, header http.Header, in *servertype.VerifyPasswordReq) (*servertype.VerifyPasswordRes, error) {
	return Post[servertype.VerifyPasswordRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/auth/v1/verify_password", header, in)
}

// UserCreate A 主体创建用户。
func UserCreateApi(ctx context.Context, header http.Header, in *servertype.UserCreateReq) (*servertype.UserCreateRes, error) {
	return Post[servertype.UserCreateRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/create", header, in)
}

// ConversationMembers A 主体查会话成员 ID（群聊/圈子同一张会话成员表）。
func ConversationMembersApi(ctx context.Context, header http.Header, in *servertype.ConversationMembersReq) (*servertype.ConversationMembersRes, error) {
	return Post[servertype.ConversationMembersRes](ctx, commonconfig.BeaverMessageUrl+"/beaver/api/message/chat/v1/conversation_members", header, in)
}
