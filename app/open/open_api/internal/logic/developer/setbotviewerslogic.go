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

	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

var _ = logx.WithContext

type SetBotViewersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewSetBotViewersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetBotViewersLogic {
	return &SetBotViewersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetBotViewers", ctx),
	}
}

func (l *SetBotViewersLogic) SetBotViewers(req *types.SetBotViewersReq) (resp *types.SetBotViewersRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	if _, err := loadOwnedBot(l.svcCtx.DB, req.UserID, req.BotID); err != nil {
		return nil, err
	}

	// diff 增删：仅操作 role=viewer 行，不影响 role=admin，未变更的不动。
	tx := l.svcCtx.DB.Begin()
	if err := syncBotMembers(tx, req.BotID, botmodels.BotMemberRoleViewer, req.UserIDs, req.UserID); err != nil {
		tx.Rollback()
		return nil, errors.New("更新可见用户失败")
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("更新可见用户失败")
	}
	return &types.SetBotViewersRes{}, nil
}
