/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package auth_public

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type GetTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTokenLogic {
	return &GetTokenLogic{
		ctx:    ctx,
		logger: beaverlog.New("get_token", ctx),
		svcCtx: svcCtx,
	}
}

func (l *GetTokenLogic) GetToken(req *types.GetTokenReq) (resp *types.GetTokenRes, err error) {
	if req.DigitalKey == "" || req.DigitalSecret == "" {
		return nil, errors.New("digitalKey 或 digitalSecret 错误")
	}

	var partner digitalmodels.OpenDigital
	if err := l.svcCtx.DB.Where(
		"digital_key = ? AND digital_secret_hash = ? AND runtime = ?",
		req.DigitalKey, req.DigitalSecret, digitalmodels.DigitalRuntimeExternal,
	).First(&partner).Error; err != nil {
		l.logger.Warn(model.LogMsg{
			Text: "数字伙伴凭证错误",
			Data: map[string]any{"digitalKey": req.DigitalKey},
		})
		return nil, errors.New("digitalKey 或 digitalSecret 错误")
	}

	if partner.Status != digitalmodels.DigitalStatusEnabled {
		return nil, errors.New("数字伙伴已禁用")
	}

	accessTokenBytes := make([]byte, 32)
	_, _ = rand.Read(accessTokenBytes)
	accessToken := hex.EncodeToString(accessTokenBytes)

	now := time.Now()
	expiresAt := now.Add(2 * time.Hour)
	tokenRecord := digitalmodels.OpenDigitalToken{
		DigitalID: partner.DigitalID,
		TokenHash: accessToken,
		ExpiresAt: expiresAt,
	}

	if err := l.svcCtx.DB.Create(&tokenRecord).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "创建访问令牌失败",
			Data: map[string]any{"digitalKey": req.DigitalKey, "err": err.Error()},
		})
		return nil, errors.New("生成令牌失败")
	}

	l.logger.Info(model.LogMsg{
		Text: "外接数字伙伴令牌签发成功",
		Data: map[string]any{"digitalKey": req.DigitalKey},
	})

	return &types.GetTokenRes{
		AccessToken: accessToken,
		ExpiresIn:   7200,
		TokenType:   "Bearer",
	}, nil
}
