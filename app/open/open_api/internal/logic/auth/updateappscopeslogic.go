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

package auth

import (
	"context"
	"errors"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/constants"
)

type UpdateAppScopesLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新应用权限
func NewUpdateAppScopesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAppScopesLogic {
	return &UpdateAppScopesLogic{
		logger: beaverlog.New("update_app_scopes", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateAppScopesLogic) UpdateAppScopes(req *types.UpdateAppScopesReq) (resp *types.UpdateAppScopesRes, err error) {

	// 查询应用
	var app oauthmodels.OpenOAuth
	if err := l.svcCtx.DB.Where("oauth_id = ? AND owner_id = ?", req.OAuthID, req.UserID).First(&app).Error; err != nil {
		return nil, errors.New("应用不存在或无权限")
	}

	// 3. 验证权限合法性
	validScopes := make(map[string]bool)
	for _, scope := range constants.AllScopes {
		validScopes[string(scope)] = true
	}

	for _, scope := range req.Scopes {
		if !validScopes[scope] {
			return nil, errors.New("无效的权限: " + scope)
		}
	}

	// 4. 确保默认权限始终存在
	// 创建 req.Scopes 的 set
	scopeSet := make(map[string]bool)
	for _, s := range req.Scopes {
		scopeSet[s] = true
	}

	// 添加缺失的默认权限
	for _, s := range constants.DefaultScopes {
		scopeStr := string(s)
		if !scopeSet[scopeStr] {
			req.Scopes = append(req.Scopes, scopeStr)
		}
	}

	// 5. 保存（列名对应 OpenOAuth.SupportedScopes，由 Scopes.Value 序列化为 JSON 数组）
	if err := l.svcCtx.DB.Model(&app).Update("supported_scopes", oauthmodels.Scopes(req.Scopes)).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "更新权限失败", Data: map[string]interface{}{"err": err}})
		return nil, errors.New("更新权限失败")
	}

	l.logger.Info(model.LogMsg{Text: "应用权限更新成功", Data: map[string]interface{}{"oauth_id": req.OAuthID, "scopes": req.Scopes}})

	return &types.UpdateAppScopesRes{}, nil
}
