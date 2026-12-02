/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package bot

import (
	"github.com/beaver-im/beaver-server-open/remote/account"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
)

type ApplyBotWorkIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewApplyBotWorkIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyBotWorkIdLogic {
	return &ApplyBotWorkIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("apply_bot_work_id", ctx),
	}
}

// ApplyBotWorkId 手动申请工号：创建 IM 用户，拿到 B+6 位工号写回 open_bot.user_id。
// 幂等：已申请过直接返回现有工号，不重复建号。名称/头像/简介创建时落在本地表，
// 这里一并同步到 IM 用户资料（申请之后以 IM 侧为准）。
func (l *ApplyBotWorkIdLogic) ApplyBotWorkId(req *types.ApplyBotWorkIdReq) (*types.ApplyBotWorkIdRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	row, err := loadOwnedBot(l.svcCtx.DB, req.UserID, req.BotID)
	if err != nil {
		return nil, err
	}
	// 幂等：已有工号直接返回。
	if row.UserID != "" {
		return &types.ApplyBotWorkIdRes{BotID: row.BotID, UserID: row.UserID}, nil
	}

	createRes, err := account.UserCreateApi(l.ctx, nil, &accounttype.UserCreateReq{
		NickName: row.Name,
		Abstract: row.Description,
		UserType: accounttype.UserTypeBot,
		Source:   accounttype.SourceGroup,
	})
	if err != nil {
		return nil, errors.New("申请工号失败，请重试")
	}
	if createRes == nil || createRes.UserID == "" {
		return nil, errors.New("申请工号失败：未返回工号")
	}
	workID := createRes.UserID

	// 新建的 IM 用户默认「正常」。机器人还是草稿（未发布）时立即置为禁用，
	// 等发布才真正可用；已发布的保持正常，避免出现「本地已发布、IM 却不可用」的错位。
	userStatus := accounttype.UserStatusNormal
	if row.Status != botmodels.BotStatusPublished {
		userStatus = accounttype.UserStatusDisabled
	}
	if _, err := account.UpdateUsersStatusApi(l.ctx, nil, &accounttype.UpdateUsersStatusReq{
		UserIDs: []string{workID},
		Status:  userStatus,
	}); err != nil {
		l.logger.Error(model.LogMsg{Text: "同步新工号的 IM 状态失败", Data: map[string]any{"userId": workID, "status": userStatus, "err": err.Error()}})
		return nil, errors.New("申请工号失败，请重试")
	}

	// 头像同步到 IM 用户（创建 IM 用户时还不存在，现在补上）。
	if row.Avatar != "" {
		_, _ = account.UserUpdateDisplayApi(l.ctx, nil, &accounttype.UserUpdateDisplayReq{
			UserID: workID,
			Avatar: row.Avatar,
		})
	}

	if err := l.svcCtx.DB.Model(&botmodels.OpenBot{}).
		Where("id = ?", row.ID).
		Update("user_id", workID).Error; err != nil {
		return nil, errors.New("保存工号失败，请重试")
	}

	l.logger.Info(model.LogMsg{Text: "工号申请成功", Data: map[string]any{"botId": row.BotID, "userId": workID}})
	return &types.ApplyBotWorkIdRes{BotID: row.BotID, UserID: workID}, nil
}
