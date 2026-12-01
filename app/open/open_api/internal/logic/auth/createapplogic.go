/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package auth

import (
	"context"
	"errors"
	"fmt"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/google/uuid"
)

type CreateAppLogic struct {
	logger *beaverlog.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建应用
func NewCreateAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAppLogic {
	return &CreateAppLogic{
		logger: beaverlog.New("create_app", ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateAppLogic) CreateApp(req *types.CreateAppReq) (resp *types.CreateAppRes, err error) {
	oauthID := fmt.Sprintf("oauth_%s", uuid.New().String()[:8])
	oauthSecret := uuid.New().String() + uuid.New().String()

	app := oauthmodels.OpenOAuth{
		OAuthID:         oauthID,
		OAuthSecret:     oauthSecret,
		Name:            req.Name,
		Description:     req.Description,
		OwnerID:         req.UserID,
		Status:          1,
		Icon:            req.Icon,
		SupportedScopes: oauthmodels.DefaultScopes(),
		AccessTokenTTL:  7200,
		RefreshTokenTTL: 2592000,
	}

	if err := l.svcCtx.DB.Create(&app).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建应用失败", Data: map[string]interface{}{"err": err}})
		return nil, errors.New("创建应用失败")
	}

	l.logger.Info(model.LogMsg{Text: "应用创建成功", Data: map[string]interface{}{"oauth_id": oauthID, "user_id": req.UserID}})

	return &types.CreateAppRes{
		OAuthID:     oauthID,
		OAuthSecret: oauthSecret,
	}, nil
}
