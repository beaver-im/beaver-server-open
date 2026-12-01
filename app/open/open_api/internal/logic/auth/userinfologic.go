/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package auth

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type UserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 当前登录用户资料（刷新验票 + 拉取最新昵称头像）
func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("UserInfo", ctx),
	}
}

func (l *UserInfoLogic) UserInfo(req *types.UserInfoReq) (resp *types.UserInfoRes, err error) {
	// 身份采信网关注入的 Beaver-User-Id；网关已验开发者票，失效票到不了这里。
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}

	res, err := server.UserInfoApi(l.ctx, nil, &servertype.UserInfoReq{UserID: req.UserID})
	if err != nil || res == nil || res.UserInfo == nil {
		l.logger.Error(model.LogMsg{Text: "查询当前用户资料失败", Data: map[string]interface{}{"user_id": req.UserID, "err": err}})
		return nil, errors.New("获取用户信息失败")
	}

	return &types.UserInfoRes{
		UserID:   res.UserInfo.UserID,
		NickName: res.UserInfo.NickName,
		Avatar:   res.UserInfo.Avatar,
	}, nil
}
