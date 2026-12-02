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
	"github.com/beaver-im/beaver-server-open/remote/account"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	"context"
	"errors"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"github.com/beaver-im/beaver-server-open/remote/agent"
	agenttype "github.com/beaver-im/beaver-server-open/types/remote/agent"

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
// 数字伙伴三模块状态在此对齐：
//   - OpenDigital.status（1已发布 2未发布）
//   - AI Agent.status（1启用 2停用）—— 创建时停用，发布才启用
//   - IM user.status（1正常 2禁用）—— 申请工号时禁用，发布才正常
//
// 先联动外部两个模块，都成功后才落本地状态位；任一失败即中止并回滚已生效的模块，
// 避免「本地显示已发布、大脑/账号却不可用」的错位。不动 version（编排乐观锁，与发布无关）。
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

	publishing := req.Status == digitalmodels.DigitalStatusPublished
	if err := l.applyModuleStatus(partner, publishing); err != nil {
		return nil, err
	}

	if err := l.svcCtx.DB.Model(partner).Update("status", req.Status).Error; err != nil {
		// 本地落库失败：把外部模块改回原状态，避免大脑/账号与本地状态不一致。
		l.applyModuleStatus(partner, !publishing)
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

// applyModuleStatus 把大脑与 IM 账号切到发布/未发布对应的状态。
// publishing=true 启用（Agent=1、user=1），false 停用（Agent=2、user=2）。
// 未建大脑（external）、未申请工号的模块跳过。任一步失败即返回错误。
func (l *SetDigitalStatusLogic) applyModuleStatus(partner *digitalmodels.OpenDigital, publishing bool) error {
	agentStatus := agenttype.AgentStatusDisabled
	userStatus := accounttype.UserStatusDisabled
	if publishing {
		agentStatus = agenttype.AgentStatusEnabled
		userStatus = accounttype.UserStatusNormal
	}

	// 大脑：external 模式没有 Agent，跳过。
	if partner.AgentID != "" {
		if _, err := agent.UpdateAgentApi(l.ctx, nil, &agenttype.UpdateAgentReq{
			AgentID: partner.AgentID,
			Status:  agentStatus,
		}); err != nil {
			l.logger.Error(model.LogMsg{Text: "切换 Agent 状态失败", Data: map[string]any{
				"digitalId": partner.DigitalID, "agentId": partner.AgentID, "status": agentStatus, "err": err.Error(),
			}})
			return errors.New("切换大脑状态失败")
		}
	}

	// IM 账号：未申请工号的数字伙伴没有 IM 用户，跳过。
	if partner.UserID != "" {
		if _, err := account.UpdateUsersStatusApi(l.ctx, nil, &accounttype.UpdateUsersStatusReq{
			UserIDs: []string{partner.UserID},
			Status:  userStatus,
		}); err != nil {
			// IM 切失败：把已切成功的大脑改回去，保持一致。
			if partner.AgentID != "" {
				rollbackStatus := agenttype.AgentStatusEnabled
				if publishing {
					rollbackStatus = agenttype.AgentStatusDisabled
				}
				_, _ = agent.UpdateAgentApi(l.ctx, nil, &agenttype.UpdateAgentReq{
					AgentID: partner.AgentID,
					Status:  rollbackStatus,
				})
			}
			l.logger.Error(model.LogMsg{Text: "切换 IM 用户状态失败", Data: map[string]any{
				"digitalId": partner.DigitalID, "userId": partner.UserID, "status": userStatus, "err": err.Error(),
			}})
			return errors.New("切换 IM 状态失败")
		}
	}
	return nil
}
