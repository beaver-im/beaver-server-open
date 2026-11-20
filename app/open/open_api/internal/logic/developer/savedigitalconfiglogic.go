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
	"github.com/beaver-im/beaver-server-open/remote/ai"
	aitype "github.com/beaver-im/beaver-server-open/types/remote/ai"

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

// 保存数字伙伴配置：绑定 Agent + 把编排（人设/模型/开场/变量/工具/MCP/工作流）转写进 AI 的 Agent，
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

	// 2) 编排转写 Agent：builtin 编排 JSON 与 workflow 编排 JSON 分别落到 Agent 对应字段。
	if req.BuiltinConfig != "" {
		if effectiveAgentID == "" {
			return nil, errors.New("builtin 编排需要先绑定 agentId")
		}
		if err := l.applyBuiltinConfig(effectiveAgentID, req.BuiltinConfig); err != nil {
			return nil, err
		}
	}
	if req.WorkflowConfig != "" {
		if effectiveAgentID == "" {
			return nil, errors.New("workflow 编排需要先绑定 agentId")
		}
		if _, err := ai.UpdateAgentApi(l.ctx, nil, &aitype.UpdateAgentReq{
			AgentID:        effectiveAgentID,
			WorkflowConfig: req.WorkflowConfig,
		}); err != nil {
			return nil, errors.New("保存工作流编排失败")
		}
	}

	// 3) 渠道参数（external callbackUrl）落 open 侧本地表，与大脑无关。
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

// builtinConfigPayload 前端 builtin 编排 JSON 的结构（workspace.ts save 的 payload）。
// 嵌套结构用 RawMessage 原样保留，再以 JSON 字符串交给 AI 侧 update_agent（其对 JSON 字段做 _json_load）。
type builtinConfigPayload struct {
	SystemPrompt     string          `json:"systemPrompt"`
	LlmModelId       string          `json:"llmModelId"`
	ModelParams      json.RawMessage `json:"modelParams"`
	OpeningMessage   string          `json:"openingMessage"`
	OpeningQuestions json.RawMessage `json:"openingQuestions"`
	Variables        json.RawMessage `json:"variables"`
	Tools            json.RawMessage `json:"tools"`
	McpServerIds     json.RawMessage `json:"mcpServerIds"`
}

// applyBuiltinConfig 把 builtin 编排 JSON 转写进 Agent（人设/模型/开场/变量/工具/MCP）。
func (l *SaveDigitalConfigLogic) applyBuiltinConfig(agentID, raw string) error {
	var p builtinConfigPayload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return errors.New("builtinConfig JSON 格式错误")
	}
	_, err := ai.UpdateAgentApi(l.ctx, nil, &aitype.UpdateAgentReq{
		AgentID:          agentID,
		SystemPrompt:     p.SystemPrompt,
		LlmModelId:       p.LlmModelId,
		ModelParams:      rawJSON(p.ModelParams),
		OpeningMessage:   p.OpeningMessage,
		OpeningQuestions: rawJSON(p.OpeningQuestions),
		Variables:        rawJSON(p.Variables),
		Tools:            rawJSON(p.Tools),
		McpServerIds:     rawJSON(p.McpServerIds),
	})
	if err != nil {
		return errors.New("保存人设编排失败")
	}
	return nil
}

// rawJSON 把 RawMessage 转成 AI 侧要的 JSON 字符串；空/null 返回空串（AI 侧据此跳过该字段）。
func rawJSON(r json.RawMessage) string {
	if len(r) == 0 || string(r) == "null" {
		return ""
	}
	return string(r)
}
