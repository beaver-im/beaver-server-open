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
	"encoding/json"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"github.com/beaver-im/beaver-server-open/remote/agent"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type GetDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取数字伙伴编排配置
func NewGetDigitalConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDigitalConfigLogic {
	return &GetDigitalConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetDigitalConfig", ctx),
	}
}

func (l *GetDigitalConfigLogic) GetDigitalConfig(req *types.GetDigitalConfigReq) (resp *types.GetDigitalConfigRes, err error) {
	if req.DigitalID == "" {
		return nil, errors.New("digitalId 不能为空")
	}
	if _, err := loadOwnedDigital(l.svcCtx.DB, req.UserID, req.DigitalID); err != nil {
		return nil, err
	}

	var digital digitalmodels.OpenDigital
	if err := l.svcCtx.DB.Where("digital_id = ?", req.DigitalID).First(&digital).Error; err != nil {
		return nil, errors.New("数字伙伴不存在")
	}
	resp = &types.GetDigitalConfigRes{
		DigitalID: req.DigitalID,
		Runtime:   digital.Runtime,
		AgentID:   digital.AgentID,
	}

	// 编排详情从 AI 侧 agents 表读，open 只持有 agent_id 引用。
	if digital.AgentID != "" && digital.Runtime != digitalmodels.DigitalRuntimeExternal {
		if agentRes, aErr := agent.GetAgentApi(l.ctx, nil, &agenttype.GetAgentReq{AgentID: digital.AgentID}); aErr == nil && agentRes.Agent != nil && agentRes.Agent.ConfigDetail != nil {
			var detail types.AgentConfigDetail
			if b, mErr := json.Marshal(agentRes.Agent.ConfigDetail); mErr == nil && json.Unmarshal(b, &detail) == nil {
				resp.ConfigDetail = &detail
			}
		}
	}

	// 只返回渠道参数(非大脑)。人设/工作流走 AI 服务 agents 表的 config_detail,由 agent_id 引用。
	var ch digitalmodels.OpenDigitalChannelConfig
	if err := l.svcCtx.DB.Where("digital_id = ?", req.DigitalID).First(&ch).Error; err == nil && ch.ExternalConfig != nil {
		if b, mErr := json.Marshal(ch.ExternalConfig); mErr == nil {
			resp.ExternalConfig = string(b)
		}
	}
	return resp, nil
}
