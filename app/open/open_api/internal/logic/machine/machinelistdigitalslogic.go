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

type MachineListDigitalsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMachineListDigitalsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineListDigitalsLogic {
	return &MachineListDigitalsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("machine_listdigitals", ctx),
	}
}

// MachineListDigitals 数字伙伴列表。
func (l *MachineListDigitalsLogic) MachineListDigitals(req *types.MachineListDigitalsReq) (*types.MachineListDigitalsRes, error) {
	out, err := l.svcCtx.OpenRpc.ListDigitals(l.ctx, &open_rpc.ListDigitalsReq{
		Source:   req.Source,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	list := make([]types.MachineDigitalItem, 0, len(out.List))
	for _, item := range out.List {
		list = append(list, types.MachineDigitalItem{
			DigitalID:    item.DigitalId,
			Name:         item.Name,
			Description:  item.Description,
			Avatar:       item.Avatar,
			OwnerID:      item.OwnerId,
			Runtime:      item.Runtime,
			Visibility:   item.Visibility,
			Status:       item.Status,
			Source:       item.Source,
			AppID:        item.AppId,
			CreatedAt:    item.CreatedAt,
			SystemPrompt: item.SystemPrompt,
			LlmModelID:   item.LlmModelId,
			Tools:        item.Tools,
			McpServerIDs: item.McpServerIds,
		})
	}
	return &types.MachineListDigitalsRes{Total: out.Total, List: list}, nil
}
