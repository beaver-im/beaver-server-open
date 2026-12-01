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
	"context"
	"errors"

	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	uuidUtil "github.com/beaver-im/beaver-server-open/utils/uuid"
)

type CreateBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBotLogic {
	return &CreateBotLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("portal_create_bot", ctx),
	}
}

// CreateBot 创建群通知机器人：只落平台身份与凭证，不建 IM 用户。
// 工号由用户之后在设置里手动「申请工号」生成（对齐数字伙伴的创建/申请分离），
// 未申请工号的机器人不在 IM 里存在，不能入群、不能推送。
func (l *CreateBotLogic) CreateBot(req *types.CreateBotReq) (*types.CreateBotRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}

	visibility := req.Visibility
	if visibility == "" {
		visibility = botmodels.BotVisibilityPrivate
	}

	rpcRes, err := domain.CreateBot(l.ctx, l.svcCtx.DB, &domain.CreateBotReq{
		BotId:       uuidUtil.NewV4().String(),
		OwnerId:     req.UserID,
		Name:        req.Name,
		Avatar:      req.Avatar,
		Description: req.Description,
		Visibility:  visibility,
	})
	if err != nil {
		return nil, errors.New("创建机器人失败")
	}

	return &types.CreateBotRes{
		BotID:      rpcRes.BotId,
		Avatar:     rpcRes.Avatar,
		WebhookURL: buildBotWebhookURL(l.svcCtx.Config.Domain, rpcRes.Token),
		Token:      rpcRes.Token,
		Secret:     rpcRes.SignatureSecret,
	}, nil
}
