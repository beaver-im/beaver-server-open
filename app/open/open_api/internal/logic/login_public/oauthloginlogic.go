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
 */

package login_public

import (
	"context"
	"errors"
	"github.com/beaver-im/beaver-server-open/remote/account"
	authcli "github.com/beaver-im/beaver-server-open/remote/auth"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	authremotetype "github.com/beaver-im/beaver-server-open/types/remote/auth"
	"time"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-open/utils/jwts"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type OAuthLoginLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOAuthLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAuthLoginLogic {
	return &OAuthLoginLogic{
		logger: beaverlog.New("oauth_login", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OAuthLoginLogic) OAuthLogin(req *types.OAuthLoginReq) (resp *types.OAuthLoginRes, err error) {
	if req.Code == "" {
		return nil, errors.New("授权码不能为空")
	}

	// 门户 OAuth 应用 id 由客户端下发（客户端发起授权时用的就是它），服务端不再持有该配置。
	oauthID := req.OAuthID
	if oauthID == "" {
		return nil, errors.New("缺少 oauthId")
	}

	var app oauthmodels.OpenOAuth
	if err := l.svcCtx.DB.Where("oauth_id = ?", oauthID).First(&app).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询门户 OAuth 应用失败", Data: map[string]interface{}{"oauth_id": oauthID, "err": err.Error()}})
		return nil, errors.New("门户 OAuth 应用不存在")
	}

	rpcResp, err := domain.ExchangeToken(l.ctx, l.svcCtx.DB, &domain.ExchangeTokenReq{
		OauthId: oauthID,
		Code:    req.Code,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "code 换 token 失败", Data: map[string]interface{}{"oauth_id": oauthID, "err": err.Error()}})
		return nil, errors.New("授权码换取令牌失败")
	}
	if rpcResp.AccessToken == "" {
		return nil, errors.New("授权码换取令牌失败")
	}

	var tokenRecord oauthmodels.OpenOAuthToken
	if err := l.svcCtx.DB.Where("access_token_hash = ?", rpcResp.AccessToken).First(&tokenRecord).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询 OAuth token 失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("获取用户信息失败")
	}

	userRes, err := account.UserInfoApi(l.ctx, nil, &accounttype.UserInfoReq{
		UserID: tokenRecord.UserID,
	})
	if err != nil || userRes.UserInfo == nil {
		l.logger.Error(model.LogMsg{Text: "查询用户信息失败", Data: map[string]interface{}{"user_id": tokenRecord.UserID, "err": err.Error()}})
		return nil, errors.New("获取用户信息失败")
	}

	secretKey := l.svcCtx.Config.Auth.Developer.AccessSecret
	expireHours := l.svcCtx.Config.Auth.Developer.AccessExpire / 3600
	if expireHours == 0 {
		expireHours = 12
	}

	// 生成会话 ID：签进票面并注册到鉴权中心，同一 (user, portal) 的旧 sid 当场覆盖。
	sid := jwts.NewSID()

	token, err := jwts.GenToken(jwts.JwtPayLoad{
		UserID:   userRes.UserInfo.UserID,
		NickName: userRes.UserInfo.NickName,
		SID:      sid,
	}, secretKey, int(expireHours), jwts.AudienceDeveloper)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "生成 token 失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("服务内部异常")
	}

	// 注册会话到鉴权中心：网关凭 sid 校验登录态，重新登录/作废准实时生效。
	if err = authcli.RegisterSessionApi(l.ctx, authremotetype.RegisterSessionReq{
		SID:      sid,
		Audience: jwts.AudienceDeveloper,
		UserID:   userRes.UserInfo.UserID,
		Group:    "portal",
		TTL:      int64(expireHours) * 3600,
	}); err != nil {
		l.logger.Error(model.LogMsg{Text: "注册开发者门户会话失败", Data: map[string]interface{}{"user_id": userRes.UserInfo.UserID, "err": err.Error()}})
		return nil, errors.New("服务内部异常")
	}

	expireAt := time.Now().Add(time.Duration(expireHours) * time.Hour).UnixMilli()
	l.logger.Info(model.LogMsg{Text: "OAuth 登录成功", Data: map[string]interface{}{"user_id": userRes.UserInfo.UserID, "nick_name": userRes.UserInfo.NickName}})

	return &types.OAuthLoginRes{
		Token:    token,
		UserID:   userRes.UserInfo.UserID,
		NickName: userRes.UserInfo.NickName,
		Avatar:   userRes.UserInfo.Avatar,
		ExpireAt: expireAt,
	}, nil
}
