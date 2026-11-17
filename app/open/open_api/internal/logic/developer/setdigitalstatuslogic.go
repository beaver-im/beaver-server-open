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

package developer

import (
	"context"
	"errors"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type SetDigitalStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewSetDigitalStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetDigitalStatusLogic {
	return &SetDigitalStatusLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("set_digital_status", ctx)}
}

// SetDigitalStatus 发布 / 取消发布。
//
// 未发布是草稿：外接侧换 token 与按 ID 取身份都会被拒，只有创建者和管理员看得见。
// 这里只改状态位，不动 version —— version 是编排配置的乐观锁版本，跟发布无关。
func (l *SetDigitalStatusLogic) SetDigitalStatus(req *types.SetDigitalStatusReq) (resp *types.SetDigitalStatusRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	if req.Status != digitalmodels.DigitalStatusPublished && req.Status != digitalmodels.DigitalStatusUnpublished {
		return nil, errors.New("status 无效")
	}
	partner, err := loadOwnedDigital(l.svcCtx.DB, req.UserID, req.DigitalID)
	if err != nil {
		return nil, err
	}
	// 幂等：状态本来就对就直接返回，不写库也不刷 updated_at。
	if partner.Status == req.Status {
		return &types.SetDigitalStatusRes{Status: partner.Status}, nil
	}
	if err := l.svcCtx.DB.Model(partner).Update("status", req.Status).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "更新数字伙伴发布状态失败",
			Data: map[string]any{"digitalId": partner.DigitalID, "status": req.Status, "err": err.Error()},
		})
		return nil, errors.New("更新发布状态失败")
	}
	l.logger.Info(model.LogMsg{
		Text: "数字伙伴发布状态已更新",
		Data: map[string]any{"digitalId": partner.DigitalID, "status": req.Status},
	})
	return &types.SetDigitalStatusRes{Status: req.Status}, nil
}
