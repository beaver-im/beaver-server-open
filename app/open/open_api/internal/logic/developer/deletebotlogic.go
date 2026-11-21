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

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type DeleteBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewDeleteBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBotLogic {
	return &DeleteBotLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("portal_delete_bot", ctx)}
}

func (l *DeleteBotLogic) DeleteBot(req *types.DeleteBotReq) (*types.DeleteBotRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	row, err := loadOwnedBot(l.svcCtx.DB, req.UserID, req.BotID)
	if err != nil {
		return nil, err
	}

	if _, err := domain.DeleteBot(l.ctx, l.svcCtx.DB, &domain.DeleteBotReq{BotId: row.BotID}); err != nil {
		return nil, errors.New("删除失败")
	}

	// 已申请工号的，把 IM 用户一并标记删除，避免留下没人管的孤儿账号。
	// 失败只记日志：机器人记录已删，不能因为 IM 侧抖动让用户卡在删不掉的状态。
	if row.UserID != "" {
		if _, err := server.UpdateUsersStatusApi(l.ctx, nil, &servertype.UpdateUsersStatusReq{
			UserIDs: []string{row.UserID},
			Status:  servertype.UserStatusDeleted,
		}); err != nil {
			l.logger.Error(model.LogMsg{Text: "删除机器人后标记 IM 用户失败", Data: map[string]interface{}{"userId": row.UserID, "err": err.Error()}})
		}
	}

	return &types.DeleteBotRes{}, nil
}
