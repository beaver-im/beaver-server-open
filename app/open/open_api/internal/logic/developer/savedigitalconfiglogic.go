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
	"encoding/json"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type SaveDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 保存数字伙伴配置：只做「绑定 Agent」+「保存渠道参数」，不再写任何 AI 大脑配置。
// 人设/模型/工具/MCP/工作流统一在 AI 服务 agents 表，open 侧只存 agent_id 引用。
func NewSaveDigitalConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDigitalConfigLogic {
	return &SaveDigitalConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SaveDigitalConfig", ctx),
	}
}

func (l *SaveDigitalConfigLogic) SaveDigitalConfig(req *types.SaveDigitalConfigReq) (resp *types.SaveDigitalConfigRes, err error) {
	if req.DigitalID == "" {
		return nil, errors.New("digitalId 不能为空")
	}
	partner, err := loadOwnedDigital(l.svcCtx.DB, req.UserID, req.DigitalID)
	if err != nil {
		return nil, err
	}

	// 1) 绑定 Agent：builtin/workflow 必须绑；external 可不绑（外部自己跑大脑）。
	if req.AgentID != "" {
		if partner.Runtime == digitalmodels.DigitalRuntimeExternal {
			return nil, errors.New("external 模式不绑 Agent，大脑在外部")
		}
		if err := l.svcCtx.DB.Model(&digitalmodels.OpenDigital{}).
			Where("digital_id = ?", req.DigitalID).
			Updates(map[string]any{"agent_id": req.AgentID, "version": gorm.Expr("version + 1")}).Error; err != nil {
			return nil, errors.New("绑定 Agent 失败")
		}
	} else if partner.Runtime != digitalmodels.DigitalRuntimeExternal && partner.AgentID == "" {
		return nil, errors.New("builtin/workflow 模式必须绑定 agentId")
	}

	// 2) 只保存渠道参数（external callbackUrl），不再写 Builtin/Workflow 大脑 JSON。
	if req.ExternalConfig != "" {
		var ec digitalmodels.ExternalConfig
		if err := json.Unmarshal([]byte(req.ExternalConfig), &ec); err != nil {
			return nil, errors.New("externalConfig JSON 格式错误")
		}
		var ch digitalmodels.OpenDigitalChannelConfig
		err := l.svcCtx.DB.Where("digital_id = ?", req.DigitalID).First(&ch).Error
		if err == nil {
			if err := l.svcCtx.DB.Model(&ch).Update("external_config", &ec).Error; err != nil {
				return nil, errors.New("保存渠道参数失败")
			}
		} else {
			ch = digitalmodels.OpenDigitalChannelConfig{DigitalID: req.DigitalID, ExternalConfig: &ec}
			if err := l.svcCtx.DB.Create(&ch).Error; err != nil {
				return nil, errors.New("保存渠道参数失败")
			}
		}
	}

	return &types.SaveDigitalConfigRes{}, nil
}
