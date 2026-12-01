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

package oauth_public

import (
	"context"
	"time"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	oauthmiddle "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/middle/oauth"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type GetQrCodeSceneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetQrCodeSceneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetQrCodeSceneLogic {
	return &GetQrCodeSceneLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_qrcode_scene", ctx),
	}
}

func (l *GetQrCodeSceneLogic) GetQrCodeScene(req *types.GetQrCodeSceneReq) (resp *types.GetQrCodeSceneRes, err error) {
	qrCode, err := l.svcCtx.OAuth.LoadScene(req.SceneID)
	if err != nil {
		return nil, err
	}

	var app oauthmodels.OpenOAuth
	if err := l.svcCtx.DB.Where("oauth_id = ? AND status = ?", qrCode.OAuthID, 1).First(&app).Error; err != nil {
		return nil, err
	}

	expireIn := int64(time.Until(qrCode.ExpiresAt).Seconds())
	if expireIn < 0 {
		expireIn = 0
	}

	return &types.GetQrCodeSceneRes{
		SceneID:  qrCode.SceneID,
		OAuthID:  qrCode.OAuthID,
		AppName:  app.Name,
		AppIcon:  app.Icon,
		Status:   oauthmiddle.QrStatusText(qrCode.Status),
		ExpireIn: expireIn,
		Scopes:   []string(app.SupportedScopes.OrDefault()),
	}, nil
}
