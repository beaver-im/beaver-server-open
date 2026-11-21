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
	"strings"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type UpdateBotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdateBotLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBotLogic {
	return &UpdateBotLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("portal_update_bot", ctx)}
}

func (l *UpdateBotLogic) UpdateBot(req *types.UpdateBotReq) (*types.UpdateBotRes, error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	row, err := loadOwnedBot(l.svcCtx.DB, req.UserID, req.BotID)
	if err != nil {
		return nil, err
	}

	// 展示信息以 open_bot 本地列为准（创建时还没有 IM 用户，必须能独立编辑）。
	// 已申请工号的，再同步一份到 IM 用户资料，保证客户端拿到的昵称/头像一致。
	// 用 UpdateUsers 而不是 UserUpdateDisplay，是因为后者不支持改简介，且这里要能区分「不传」和「传空串清空」。
	if req.Name != nil || req.Avatar != nil || req.Description != nil {
		// 名称是 IM 用户昵称，清空会让机器人变成无名实体，服务端兜一道（不依赖前端校验）
		if req.Name != nil {
			name := strings.TrimSpace(*req.Name)
			if len([]rune(name)) < 2 || len([]rune(name)) > 50 {
				return nil, errors.New("名称需 2-50 个字符")
			}
			req.Name = &name
		}

		localUpdates := map[string]interface{}{}
		if req.Name != nil {
			localUpdates["name"] = *req.Name
		}
		if req.Avatar != nil {
			localUpdates["avatar"] = *req.Avatar
		}
		if req.Description != nil {
			localUpdates["description"] = *req.Description
		}
		if err := l.svcCtx.DB.Model(row).Updates(localUpdates).Error; err != nil {
			return nil, errors.New("更新机器人展示信息失败")
		}

		// 未申请工号时 IM 里还没有这个实体，跳过同步；申请时会把本地三项一并带过去。
		if row.UserID != "" {
			if _, err := server.UpdateUsersApi(l.ctx, nil, &servertype.UpdateUsersReq{
				UserIDs:       []string{row.UserID},
				PatchNickName: req.Name,
				PatchAvatar:   req.Avatar,
				PatchAbstract: req.Description,
			}); err != nil {
				return nil, errors.New("同步机器人 IM 资料失败")
			}
		}
	}

	if req.Visibility != "" {
		if _, err := domain.UpdateBot(l.ctx, l.svcCtx.DB, &domain.UpdateBotReq{
			BotId:      row.BotID,
			Visibility: req.Visibility,
		}); err != nil {
			return nil, errors.New("更新机器人失败")
		}
	}

	return &types.UpdateBotRes{}, nil
}
