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

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type UpdateDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateDigitalLogic {
	return &UpdateDigitalLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("update_digital", ctx)}
}

func (l *UpdateDigitalLogic) UpdateDigital(req *types.UpdateDigitalReq) (resp *types.UpdateDigitalRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	partner, err := loadOwnedDigital(l.svcCtx.DB, req.UserID, req.DigitalID)
	if err != nil {
		return nil, err
	}
	res := &types.UpdateDigitalRes{}

	// 展示信息先落本地表（创建时无 IM 用户）。已申请工号才同步到 IM 侧。
	updates := map[string]any{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if partner.UserID != "" {
		if req.Name != "" || req.Avatar != "" {
			if _, err = server.UserUpdateDisplayApi(l.ctx, nil, &servertype.UserUpdateDisplayReq{
				UserID:   partner.UserID,
				NickName: req.Name,
				Avatar:   req.Avatar,
			}); err != nil {
				return nil, errors.New("更新 IM 展示信息失败")
			}
		}
		if req.Description != "" {
			abstract := req.Description
			if _, err = server.UpdateUsersApi(l.ctx, nil, &servertype.UpdateUsersReq{
				UserIDs:       []string{partner.UserID},
				PatchAbstract: &abstract,
			}); err != nil {
				return nil, errors.New("更新简介失败")
			}
		}
	}

	// 主表字段一次性落库：可见范围、编排方式（编排方式随时可切换，旧配置保留不删）
	if req.Visibility != "" {
		updates["visibility"] = req.Visibility
	}
	if req.Runtime != "" && req.Runtime != partner.Runtime {
		updates["runtime"] = req.Runtime
		// builtin 创建的数字伙伴没有长期凭据，切到 external 时补发一把，避免切过去连不上
		if req.Runtime == digitalmodels.DigitalRuntimeExternal && partner.DigitalKey == "" {
			digitalKey, digitalSecret := generateExternalCredentials()
			updates["digital_key"] = digitalKey
			updates["digital_secret_hash"] = digitalSecret
			res.DigitalKey = digitalKey
			res.DigitalSecret = digitalSecret
		}
	}
	if len(updates) > 0 {
		if err := l.svcCtx.DB.Model(partner).Updates(updates).Error; err != nil {
			return nil, errors.New("更新失败")
		}
	}
	return res, nil
}
