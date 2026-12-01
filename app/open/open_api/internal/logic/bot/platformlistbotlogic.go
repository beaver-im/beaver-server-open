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

package bot

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

type PlatformListBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPlatformListBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformListBotLogic {
	return &PlatformListBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("bot_platform_list", ctx),
	}
}

// PlatformListBot 机器人列表。
func (l *PlatformListBotLogic) PlatformListBot(req *types.PlatformListBotReq) (*types.PlatformListBotRes, error) {
	out, err := domain.ListBots(l.ctx, l.svcCtx.DB, &domain.ListBotsReq{
		Page:        req.Page,
		PageSize:    req.PageSize,
		Keyword:     req.Keyword,
		Status:      req.Status,
		OwnerUserId: req.OwnerUserID,
	})
	if err != nil {
		return nil, err
	}
	list := make([]types.PlatformBotItem, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, types.PlatformBotItem{
			ID:               item.Id,
			BotID:            item.BotId,
			OwnerID:          item.OwnerId,
			Visibility:       item.Visibility,
			Status:           item.Status,
			SignatureEnabled: item.SignatureEnabled,
			CreatedAt:        item.CreatedAt,
		})
	}
	return &types.PlatformListBotRes{Total: out.Total, List: list}, nil
}
