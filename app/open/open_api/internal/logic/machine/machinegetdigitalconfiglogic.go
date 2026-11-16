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

package machine

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/types/open_rpc"

	beaverlog "beaver/utils/beaverlog"
)

type MachineGetDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMachineGetDigitalConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineGetDigitalConfigLogic {
	return &MachineGetDigitalConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("machine_getdigitalconfig", ctx),
	}
}

// MachineGetDigitalConfig 查询数字伙伴编排配置。
func (l *MachineGetDigitalConfigLogic) MachineGetDigitalConfig(req *types.MachineGetDigitalConfigReq) (*types.MachineGetDigitalConfigRes, error) {
	out, err := l.svcCtx.OpenRpc.GetDigitalConfig(l.ctx, &open_rpc.GetDigitalConfigReq{
		DigitalId: req.DigitalID,
	})
	if err != nil {
		return nil, err
	}
	return &types.MachineGetDigitalConfigRes{
		DigitalID:      out.DigitalId,
		Runtime:        out.Runtime,
		BuiltinConfig:  out.BuiltinConfig,
		ExternalConfig: out.ExternalConfig,
		WorkflowConfig: out.WorkflowConfig,
		AppID:          out.AppId,
	}, nil
}
