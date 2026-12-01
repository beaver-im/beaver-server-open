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

type PlatformGetDigitalByUserIDLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPlatformGetDigitalByUserIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlatformGetDigitalByUserIDLogic {
	return &PlatformGetDigitalByUserIDLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("digital_platform_by_user_id", ctx),
	}
}

// PlatformGetDigitalByUserID 按数字伙伴用户 ID 查询 Digital。
func (l *PlatformGetDigitalByUserIDLogic) PlatformGetDigitalByUserID(req *types.PlatformGetDigitalByUserIDReq) (*types.PlatformGetDigitalByUserIDRes, error) {
	out, err := domain.GetDigitalByUserID(l.ctx, l.svcCtx.DB, &domain.GetDigitalByUserIDReq{
		DigitalUserId: req.DigitalUserID,
	})
	if err != nil {
		return nil, err
	}
	return &types.PlatformGetDigitalByUserIDRes{
		Found:         out.Found,
		DigitalID:     out.DigitalId,
		DigitalKey:    out.DigitalKey,
		DigitalUserID: out.DigitalUserId,
		Runtime:       out.Runtime,
	}, nil
}
