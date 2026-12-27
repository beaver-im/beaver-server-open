/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package digital

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	uuidUtil "github.com/beaver-im/beaver-server-open/utils/uuid"
	"github.com/beaver-im/beaver-server-open/remote/agent"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type SaveDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 保存数字伙伴配置：绑定 Agent + 把编排 config_detail 原样透传给 AI 的 Agent，
// open 侧只存 agent_id 引用，不落编排副本——编排唯一真相源是 AI 服务 agents 表。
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
	//    effectiveAgentID 是本次绑定后的实际 Agent：请求带了改绑就用新的，否则用已存的。
	effectiveAgentID := partner.AgentID
	if req.AgentID != "" {
		if partner.Runtime == digitalmodels.DigitalRuntimeExternal {
			return nil, errors.New("external 模式不绑 Agent，大脑在外部")
		}
		if err := l.svcCtx.DB.Model(&digitalmodels.OpenDigital{}).
			Where("digital_id = ?", req.DigitalID).
			Updates(map[string]any{"agent_id": req.AgentID, "version": gorm.Expr("version + 1")}).Error; err != nil {
			return nil, errors.New("绑定 Agent 失败")
		}
		effectiveAgentID = req.AgentID
	} else if partner.Runtime != digitalmodels.DigitalRuntimeExternal && partner.AgentID == "" {
		return nil, errors.New("builtin/workflow 模式必须绑定 agentId")
	}

	// 2) 编排原样透传 AI：config_detail 唯一真相源在 AI 侧 agents 表，open 不解析字段。
	if req.ConfigDetail != nil {
		if effectiveAgentID == "" {
			return nil, errors.New("编排配置需要先绑定 agentId")
		}
		_, err := agent.UpdateAgentApi(l.ctx, nil, &agenttype.UpdateAgentReq{
			AgentID:      effectiveAgentID,
			ConfigDetail: toAIConfigDetail(req.ConfigDetail),
		})
		if err != nil {
			return nil, errors.New("保存编排配置失败")
		}
	}

	// 3) 渠道参数（external webhook 回调地址）落 open 侧本地表，与大脑无关。
	if req.ExternalConfig != "" {
		var ec digitalmodels.ExternalConfig
		if err := json.Unmarshal([]byte(req.ExternalConfig), &ec); err != nil {
			return nil, errors.New("externalConfig JSON 格式错误")
		}
		var ch digitalmodels.OpenDigitalChannelConfig
		err := l.svcCtx.DB.Where("digital_id = ?", req.DigitalID).First(&ch).Error
		if err == nil && ch.ExternalConfig != nil {
			// 已保存的签名密钥不由前端覆盖，避免误清空导致验签失效
			if ec.CallbackURL != "" && ec.CallbackSecret == "" {
				ec.CallbackSecret = ch.ExternalConfig.CallbackSecret
			}
		}
		if ec.CallbackURL != "" && ec.CallbackSecret == "" {
			ec.CallbackSecret = uuidUtil.NewV4().String()
		}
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

// toAIConfigDetail 把产品 API 的编排对象转成 AI 侧同构 DTO；块内字段原样透传，不做字段级映射。
func toAIConfigDetail(d *types.AgentConfigDetail) *agenttype.AgentConfigDetail {
	if d == nil {
		return nil
	}
	out := &agenttype.AgentConfigDetail{Type: d.Type}
	if d.Prompt != nil {
		out.Prompt, _ = json.Marshal(d.Prompt)
	}
	if d.Workflow != nil {
		out.Workflow, _ = json.Marshal(d.Workflow)
	}
	return out
}
