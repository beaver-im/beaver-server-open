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

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

type PlatformListAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPlatformListAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformListAppLogic {
	return &PlatformListAppLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("auth_platform_list_app", ctx),
	}
}

// PlatformListApp OAuth 应用列表。
func (l *PlatformListAppLogic) PlatformListApp(req *types.PlatformListAppReq) (*types.PlatformListAppRes, error) {
	out, err := domain.ListOpenOAuth(l.ctx, l.svcCtx.DB, &domain.ListOpenOAuthReq{
		Page:        req.Page,
		PageSize:    req.PageSize,
		Keyword:     req.Keyword,
		OwnerUserId: req.OwnerUserID,
		Status:      req.Status,
		OauthId:     req.OauthID,
	})
	if err != nil {
		return nil, err
	}
	list := make([]types.PlatformAppItem, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, types.PlatformAppItem{
			OauthID:     item.OauthId,
			Name:        item.Name,
			Description: item.Description,
			Icon:        item.Icon,
			OwnerUserID: item.OwnerUserId,
			Status:      item.Status,
			CreatedAt:   item.CreatedAt,
		})
	}
	return &types.PlatformListAppRes{Total: out.Total, List: list}, nil
}
