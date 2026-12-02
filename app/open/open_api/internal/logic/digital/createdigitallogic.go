/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package digital

import (
	"context"
	"errors"

	"github.com/google/uuid"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"github.com/beaver-im/beaver-server-open/remote/agent"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type CreateDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateDigitalLogic {
	return &CreateDigitalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("create_digital", ctx),
	}
}

func (l *CreateDigitalLogic) CreateDigital(req *types.CreateDigitalReq) (resp *types.CreateDigitalRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	runtime := req.Runtime
	if runtime != digitalmodels.DigitalRuntimeBuiltin &&
		runtime != digitalmodels.DigitalRuntimeExternal &&
		runtime != digitalmodels.DigitalRuntimeWorkflow {
		return nil, errors.New("runtime 无效")
	}
	visibility := req.Visibility
	if visibility == "" {
		visibility = digitalmodels.DigitalVisibilityPrivate
	}

	// 平台侧数字伙伴的「大脑」是 AI 服务 agents 表里的 Agent。创建时同步建一个并绑定，
	// 否则保存编排时 builtin/workflow 会因没有 agentId 而死锁。external 大脑在外部，不建。
	agentID := ""
	if runtime != digitalmodels.DigitalRuntimeExternal {
		agentRes, err := agent.CreateAgentApi(l.ctx, nil, &agenttype.CreateAgentReq{
			Name:        req.Name,
			Description: req.Description,
			OwnerUserId: req.UserID,
			Source:      agenttype.AgentSourceCustom,   // AI 侧 source 是 official|custom，非 OpenDigital 的 system|open
			Status:      agenttype.AgentStatusDisabled, // 创建时大脑不可用，发布才启用
		})
		if err != nil {
			return nil, errors.New("创建数字伙伴大脑失败")
		}
		if agentRes == nil || agentRes.AgentID == "" {
			return nil, errors.New("创建数字伙伴大脑失败：未返回 agentId")
		}
		agentID = agentRes.AgentID
	}

	// 未传头像用默认数字伙伴头像；显式兜底，不依赖 AutoMigrate 是否同步了列默认值。
	avatar := req.Avatar
	if avatar == "" {
		avatar = digitalmodels.DefaultDigitalAvatar
	}

	// 创建时不建 IM 用户：digitalId 是平台 UUID，工号留空，等用户手动申请才生成。
	partner := digitalmodels.OpenDigital{
		DigitalID:   uuid.New().String(),
		OwnerID:     req.UserID,
		AgentID:     agentID,
		Runtime:     runtime,
		Visibility:  visibility,
		Source:      digitalmodels.DigitalSourceOpen,
		Name:        req.Name,
		Description: req.Description,
		Avatar:      avatar,
		// 新建即草稿：未申请工号、编排没配完之前不该对外生效，发布走 digital_set_status。
		Status:  digitalmodels.DigitalStatusUnpublished,
		Version: 1,
	}

	res := &types.CreateDigitalRes{DigitalID: partner.DigitalID, Avatar: avatar}
	if runtime == digitalmodels.DigitalRuntimeExternal {
		digitalKey, digitalSecret := generateExternalCredentials()
		partner.DigitalKey = digitalKey
		partner.DigitalSecret = digitalSecret
		res.DigitalKey = digitalKey
		res.DigitalSecret = digitalSecret
	}

	if err := l.svcCtx.DB.Create(&partner).Error; err != nil {
		// 大脑已建但渠道落库失败：回收 Agent，避免留下无人引用的悬空 Agent。
		if agentID != "" {
			_, _ = agent.DeleteAgentApi(l.ctx, nil, &agenttype.DeleteAgentReq{AgentID: agentID})
		}
		return nil, errors.New("创建数字伙伴失败")
	}
	return res, nil
}
