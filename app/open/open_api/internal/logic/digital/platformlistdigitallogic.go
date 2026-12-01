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

package digital

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

type PlatformListDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPlatformListDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformListDigitalLogic {
	return &PlatformListDigitalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("digital_platform_list", ctx),
	}
}

// PlatformListDigital 数字伙伴列表。
func (l *PlatformListDigitalLogic) PlatformListDigital(req *types.PlatformListDigitalReq) (*types.PlatformListDigitalRes, error) {
	out, err := domain.ListDigitals(l.ctx, l.svcCtx.DB, &domain.ListDigitalsReq{
		Source:   req.Source,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	list := make([]types.PlatformDigitalItem, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, types.PlatformDigitalItem{
			DigitalID:   item.DigitalId,
			Name:        item.Name,
			Description: item.Description,
			Avatar:      item.Avatar,
			OwnerID:     item.OwnerId,
			AgentID:     item.AgentId,
			Runtime:     item.Runtime,
			Visibility:  item.Visibility,
			Status:      item.Status,
			Source:      item.Source,
			CreatedAt:   item.CreatedAt,
		})
	}
	return &types.PlatformListDigitalRes{Total: out.Total, List: list}, nil
}
