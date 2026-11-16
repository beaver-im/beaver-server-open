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

	user_models "github.com/beaver-im/beaver-server-open/pkg/app/account/account_models/user"
	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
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

func (l *CreateBotLogic) CreateBot(req *types.CreateBotReq) (*types.CreateBotRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}

	visibility := req.Visibility
	if visibility == "" {
		visibility = botmodels.BotVisibilityPrivate
	}

	if req.GroupID != "" {
		groupRes, err := server.GetGroupsListByIds(l.ctx, nil, &servertype.GetGroupsListByIdsReq{
			GroupIDs: []string{req.GroupID},
		})
		if err != nil || len(groupRes.Groups) == 0 {
			return nil, errors.New("群组不存在")
		}
	}

	userRes, err := server.UserCreate(l.ctx, nil, &servertype.UserCreateReq{
		NickName: req.Name,
		Abstract: req.Description,
		UserType: int32(user_models.UserTypeBot),
		Source:   int32(user_models.SourceGroup),
	})
	if err != nil {
		return nil, errors.New("创建机器人 IM 用户失败")
	}
	if req.Avatar != "" {
		_, _ = server.UserUpdateDisplay(l.ctx, nil, &servertype.UserUpdateDisplayReq{
			UserId: userRes.UserID,
			Avatar: req.Avatar,
		})
	}

	rpcRes, err := domain.CreateBot(l.ctx, l.svcCtx.DB, &domain.CreateBotReq{
		BotId:      userRes.UserID,
		OwnerId:    req.UserID,
		Visibility: visibility,
	})
	if err != nil {
		return nil, errors.New("创建机器人失败")
	}

	if req.GroupID != "" {
		_, err = server.AddGroupMember(l.ctx, nil, &servertype.AddGroupMemberReq{
			GroupId:    req.GroupID,
			UserId:     userRes.UserID,
			OperatedBy: req.UserID,
		})
		if err != nil {
			_, _ = domain.DeleteBot(l.ctx, l.svcCtx.DB, &domain.DeleteBotReq{BotId: userRes.UserID})
			return nil, errors.New("机器人入群失败")
		}
	}

	return &types.CreateBotRes{
		BotID:      userRes.UserID,
		WebhookURL: buildBotWebhookURL(l.svcCtx.Config.Domain, rpcRes.Token),
		Token:      rpcRes.Token,
		Secret:     rpcRes.SignatureSecret,
	}, nil
}
