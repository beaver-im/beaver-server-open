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

package login_public

import (
	"context"
	"errors"
	"fmt"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-open/utils/jwts"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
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
	verifyRes, err := server.VerifyPasswordApi(l.ctx, nil, &servertype.VerifyPasswordReq{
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

	secretKey := l.svcCtx.Config.Auth.AccessSecret
	expireHours := l.svcCtx.Config.Auth.AccessExpire / 3600
	if expireHours == 0 {
		expireHours = 12
	}

	token, err := jwts.GenToken(jwts.JwtPayLoad{
		UserID:   verifyRes.UserID,
		NickName: verifyRes.NickName,
	}, secretKey, int(expireHours), jwts.AudienceDeveloper)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "生成 token 失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("服务内部异常")
	}

	expireAt := time.Now().Add(time.Duration(expireHours) * time.Hour).UnixMilli()

	// 头像不在密码校验结果里，补查一次用户资料；取不到不阻断登录，前端回退到默认头像
	avatar := ""
	userRes, userErr := server.UserInfoApi(l.ctx, nil, &servertype.UserInfoReq{UserID: verifyRes.UserID})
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
