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

package login_public

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-open/remote/account"
	authcli "github.com/beaver-im/beaver-server-open/remote/auth"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	authremotetype "github.com/beaver-im/beaver-server-open/types/remote/auth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type LoginLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 开发者 Portal 登录
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		logger: beaverlog.New("login", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginRes, err error) {
	// 账号解析（手机号/邮箱/userId）+ 密码校验由主站一次完成，不在本地拼「先查用户再验密码」。
	verifyRes, err := account.VerifyPasswordApi(l.ctx, nil, &accounttype.VerifyPasswordReq{
		Account:  req.Username,
		Password: req.Password,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "账号密码校验调用失败", Data: map[string]interface{}{"username": req.Username, "err": err.Error()}})
		return nil, errors.New("服务内部异常")
	}
	if !verifyRes.Valid || verifyRes.UserID == "" {
		l.logger.Warn(model.LogMsg{Text: "用户名或密码错误", Data: map[string]interface{}{"username": req.Username}})
		return nil, errors.New("用户名或密码错误")
	}

	ttl := int64(l.svcCtx.Config.Auth.Developer.AccessExpire)
	res, err := authcli.IssueTicketApi(l.ctx, authremotetype.IssueTicketReq{
		Audience: authremotetype.AudienceDeveloper,
		UserID:   verifyRes.UserID,
		NickName: verifyRes.NickName,
		Group:    "portal",
		TTL:      ttl,
	})
	if err != nil || res.Token == "" {
		l.logger.Error(model.LogMsg{Text: "签发开发者门户票据失败", Data: map[string]interface{}{"user_id": verifyRes.UserID, "err": fmt.Sprint(err)}})
		return nil, errors.New("服务内部异常")
	}
	token := res.Token
	expireAt := res.ExpireAt * 1000

	// 头像不在密码校验结果里，补查一次用户资料；取不到不阻断登录，前端回退到默认头像
	avatar := ""
	userRes, userErr := account.UserInfoApi(l.ctx, nil, &accounttype.UserInfoReq{UserID: verifyRes.UserID})
	if userErr == nil && userRes != nil && userRes.UserInfo != nil {
		avatar = userRes.UserInfo.Avatar
	} else {
		l.logger.Warn(model.LogMsg{Text: "查询登录用户头像失败", Data: map[string]interface{}{"user_id": verifyRes.UserID, "err": fmt.Sprint(userErr)}})
	}

	l.logger.Info(model.LogMsg{Text: "开放平台登录成功", Data: map[string]interface{}{"user_id": verifyRes.UserID, "nick_name": verifyRes.NickName}})

	return &types.LoginRes{
		Token:    token,
		UserID:   verifyRes.UserID,
		NickName: verifyRes.NickName,
		Avatar:   avatar,
		ExpireAt: expireAt,
	}, nil
}
