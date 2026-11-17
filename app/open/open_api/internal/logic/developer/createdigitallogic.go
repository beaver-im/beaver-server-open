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

	createRes, err := server.UserCreateApi(l.ctx, nil, &servertype.UserCreateReq{
		NickName: req.Name,
		Abstract: req.Description,
		UserType: servertype.UserTypeDigital,
		Source:   servertype.SourceGroup,
	})
	if err != nil {
		return nil, errors.New("创建数字伙伴 IM 用户失败")
	}
	if req.Avatar != "" {
		_, _ = server.UserUpdateDisplayApi(l.ctx, nil, &servertype.UserUpdateDisplayReq{
			UserID: createRes.UserID,
			Avatar: req.Avatar,
		})
	}

	partner := digitalmodels.OpenDigital{
		DigitalID:  createRes.UserID,
		OwnerID:    req.UserID,
		Runtime:    runtime,
		Visibility: visibility,
		Source:     digitalmodels.DigitalSourceOpen,
		// 新建即草稿：编排没配完之前不该对外生效，发布走 digital_set_status。
		Status:  digitalmodels.DigitalStatusUnpublished,
		Version: 1,
	}

	res := &types.CreateDigitalRes{DigitalID: partner.DigitalID}
	if runtime == digitalmodels.DigitalRuntimeExternal {
		digitalKey, digitalSecret := generateExternalCredentials()
		partner.DigitalKey = digitalKey
		partner.DigitalSecret = digitalSecret
		res.DigitalKey = digitalKey
		res.DigitalSecret = digitalSecret
	}

	if err := l.svcCtx.DB.Create(&partner).Error; err != nil {
		return nil, errors.New("创建数字伙伴失败")
	}
	return res, nil
}
