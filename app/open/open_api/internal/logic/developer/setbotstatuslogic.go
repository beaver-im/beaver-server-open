/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package developer

import (
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
)

type SetBotStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewSetBotStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetBotStatusLogic {
	return &SetBotStatusLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("set_bot_status", ctx)}
}

// SetBotStatus 发布 / 取消发布。
//
// 机器人两模块状态在此对齐：
//   - OpenBot.status（1已发布 2未发布）
//   - IM user.status（1正常 2禁用）—— 申请工号时禁用，发布才正常
//
// 先联动 IM 账号，成功后才落本地状态位；落库失败把 IM 账号改回原状态，
// 避免「本地显示已发布、账号却不可用」的错位。未申请工号的跳过联动（IM 里还没这个实体）。
func (l *SetBotStatusLogic) SetBotStatus(req *types.SetBotStatusReq) (*types.SetBotStatusRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	if req.Status != botmodels.BotStatusPublished && req.Status != botmodels.BotStatusUnpublished {
		return nil, errors.New("status 无效")
	}
	row, err := loadOwnedBot(l.svcCtx.DB, req.UserID, req.BotID)
	if err != nil {
		return nil, err
	}
	// 幂等：状态本来就对就直接返回，不写库也不刷 updated_at。
	if row.Status == req.Status {
		return &types.SetBotStatusRes{Status: row.Status}, nil
	}

	publishing := req.Status == botmodels.BotStatusPublished
	if err := l.applyUserStatus(row, publishing); err != nil {
		return nil, err
	}

	if err := l.svcCtx.DB.Model(row).Update("status", req.Status).Error; err != nil {
		// 本地落库失败：把 IM 账号改回原状态，避免账号与本地状态不一致。
		_ = l.applyUserStatus(row, !publishing)
		l.logger.Error(model.LogMsg{
			Text: "更新机器人发布状态失败",
			Data: map[string]any{"botId": row.BotID, "status": req.Status, "err": err.Error()},
		})
		return nil, errors.New("更新发布状态失败")
	}
	l.logger.Info(model.LogMsg{
		Text: "机器人发布状态已更新",
		Data: map[string]any{"botId": row.BotID, "status": req.Status},
	})
	return &types.SetBotStatusRes{Status: req.Status}, nil
}

// applyUserStatus 把 IM 账号切到发布/未发布对应的状态。
// publishing=true 正常(1)，false 禁用(2)。未申请工号的跳过。
func (l *SetBotStatusLogic) applyUserStatus(row *botmodels.OpenBot, publishing bool) error {
	if row.UserID == "" {
		return nil
	}
	status := servertype.UserStatusDisabled
	if publishing {
		status = servertype.UserStatusNormal
	}
	if _, err := server.UpdateUsersStatusApi(l.ctx, nil, &servertype.UpdateUsersStatusReq{
		UserIDs: []string{row.UserID},
		Status:  status,
	}); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "切换机器人 IM 账号状态失败",
			Data: map[string]any{"userId": row.UserID, "publishing": publishing, "err": err.Error()},
		})
		return errors.New("切换机器人可用状态失败，请重试")
	}
	return nil
}
