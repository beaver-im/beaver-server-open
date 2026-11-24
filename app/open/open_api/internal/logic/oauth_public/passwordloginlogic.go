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

package oauth_public

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	util "github.com/beaver-im/beaver-server-open/utils/uuid"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/constants"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"

	"gorm.io/gorm"
)

type PasswordLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPasswordLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PasswordLoginLogic {
	return &PasswordLoginLogic{
		ctx:    ctx,
		logger: beaverlog.New("password_login", ctx),
		svcCtx: svcCtx,
	}
}

func (l *PasswordLoginLogic) PasswordLogin(req *types.PasswordLoginReq) (resp *types.PasswordLoginRes, err error) {
	var app oauthmodels.OpenOAuth
	if err := l.svcCtx.DB.Where("oauth_id = ?", req.OAuthID).First(&app).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "应用不存在",
			Data: map[string]any{"oauthId": req.OAuthID, "err": err.Error()},
		})
		return nil, fmt.Errorf("应用不存在")
	}
	if app.Status != 1 {
		l.logger.Warn(model.LogMsg{
			Text: "应用未启用",
			Data: map[string]any{"oauthId": req.OAuthID},
		})
		return nil, fmt.Errorf("应用未启用")
	}

	// 账号解析 + 密码校验由主站一次完成：调用方的 account 可能是邮箱/手机号/userId，
	// 「账号不存在」与「密码错误」在主站内部归一成 valid=false，这里不需要也不该先查用户。
	verifyRes, err := server.VerifyPasswordApi(l.ctx, nil, &servertype.VerifyPasswordReq{
		Account:  req.Account,
		Password: req.Password,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "账号密码校验调用失败",
			Data: map[string]any{"oauthId": req.OAuthID, "account": req.Account, "err": err.Error()},
		})
		return nil, fmt.Errorf("服务内部异常")
	}
	if !verifyRes.Valid || verifyRes.UserID == "" {
		l.logger.Warn(model.LogMsg{
			Text: "账号或密码错误",
			Data: map[string]any{"oauthId": req.OAuthID, "account": req.Account},
		})
		return nil, errors.New("账号或密码错误")
	}

	userID := verifyRes.UserID

	code, expireIn, err := createOAuthCode(l.svcCtx.DB, req.OAuthID, userID, "password", "")
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "生成授权码失败",
			Data: map[string]any{
				"oauthId": req.OAuthID,
				"userId":  userID,
				"err":     err.Error(),
			},
		})
		return nil, fmt.Errorf("服务内部异常")
	}

	l.logger.Info(model.LogMsg{
		Text: "账号密码登录成功",
		Data: map[string]any{
			"oauthId": req.OAuthID,
			"account": req.Account,
			"userId":  userID,
		},
	})

	return &types.PasswordLoginRes{
		Code:     code,
		ExpireIn: expireIn,
	}, nil
}

func createOAuthCode(db *gorm.DB, oauthID, userID, scene, sceneRef string) (string, int64, error) {
	if oauthID == "" || userID == "" {
		return "", 0, errors.New("参数不完整")
	}

	var app oauthmodels.OpenOAuth
	if err := db.Where("oauth_id = ? AND status = ?", oauthID, 1).First(&app).Error; err != nil {
		return "", 0, errors.New("应用不存在或未启用")
	}

	scope := app.SupportedScopes
	if scope == "" {
		scopes := []string{
			string(constants.ScopeUserProfileRead),
			string(constants.ScopeUserAvatarRead),
		}
		data, _ := json.Marshal(scopes)
		scope = string(data)
	}

	const ttl = 5 * time.Minute
	code := util.NewV4().String()
	record := oauthmodels.OpenOAuthCode{
		Code:      code,
		OAuthID:   oauthID,
		UserID:    userID,
		Scope:     scope,
		ExpiresAt: time.Now().Add(ttl),
		Scene:     scene,
		State:     sceneRef,
	}
	if err := db.Create(&record).Error; err != nil {
		return "", 0, errors.New("生成授权码失败")
	}
	return code, int64(ttl.Seconds()), nil
}
