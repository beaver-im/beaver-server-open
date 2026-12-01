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

type PlatformUpdateBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPlatformUpdateBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformUpdateBotLogic {
	return &PlatformUpdateBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("bot_platform_update", ctx),
	}
}

// PlatformUpdateBot 更新机器人。
func (l *PlatformUpdateBotLogic) PlatformUpdateBot(req *types.PlatformUpdateBotReq) (*types.PlatformUpdateBotRes, error) {
	in := &domain.UpdateBotReq{
		BotId:            req.BotID,
		Visibility:       req.Visibility,
		SignatureEnabled: req.SignatureEnabled,
		Status:           req.Status,
	}
	if req.Security != nil {
		in.Security = &domain.BotSecurity{
			KeywordsEnabled:    req.Security.KeywordsEnabled,
			Keywords:           req.Security.Keywords,
			IpWhitelistEnabled: req.Security.IPWhitelistEnabled,
			IpWhitelist:        req.Security.IPWhitelist,
		}
	}
	if _, err := domain.UpdateBot(l.ctx, l.svcCtx.DB, in); err != nil {
		return nil, err
	}
	return &types.PlatformUpdateBotRes{}, nil
}
