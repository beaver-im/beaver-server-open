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
	"errors"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	"github.com/beaver-im/beaver-server-open/commonconfig"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-open/utils/s2s"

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

// GetToken 是 open 域唯一换票端点（OAuth2 client_credentials）。
//
// 两类主体共用：内部服务走 S2S.Clients 注册表，数字伙伴（含龙虾等外部团队）走 open_digital 表。
// 凭据自检后签同一种 JWT，aud=open:api；差异只在 styp/sub，下游验签后从 claims 取身份。
func (l *GetTokenLogic) GetToken(req *types.GetTokenReq) (resp *types.GetTokenRes, err error) {
	if req.GrantType != "" && req.GrantType != commonconfig.AuthClientCredentials {
		return nil, errors.New("不支持的授权方式")
	}
	if req.ClientID == "" || req.ClientSecret == "" {
		return nil, errors.New("invalid_client")
	}

	var (
		subjectType string
		subjectID   string
		scopes      []string
	)

	// 1) 内部服务：S2S.Clients 注册表（clientId 精确匹配 + 常量时间口令比对）。
	if s, ok := s2s.AuthenticateClient(l.svcCtx.Config.S2S.Clients, req.ClientID, req.ClientSecret); ok {
		subjectType = s2s.SubjectTypeService
		subjectID = req.ClientID
		scopes = s
	} else {
		// 2) 数字伙伴：dig_xxx + 密钥查 open_digital，仅 external runtime 且已发布。
		var partner digitalmodels.OpenDigital
		if e := l.svcCtx.DB.Where(
			"digital_key = ? AND digital_secret_hash = ? AND runtime = ?",
			req.ClientID, req.ClientSecret, digitalmodels.DigitalRuntimeExternal,
		).First(&partner).Error; e != nil {
			l.logger.Warn(model.LogMsg{
				Text: "换票凭据错误",
				Data: map[string]any{"clientId": req.ClientID},
			})
			return nil, errors.New("invalid_client")
		}
		if partner.Status != digitalmodels.DigitalStatusPublished {
			return nil, errors.New("数字伙伴未发布")
		}
		subjectType = s2s.SubjectTypeDigital
		subjectID = partner.DigitalID
	}

	ttl := s2s.TokenTTL
	accessToken, err := s2s.IssueToken(s2s.IssueArgs{
		Secret:      l.svcCtx.Config.S2S.Secret,
		Issuer:      l.svcCtx.Config.Name,
		ClientID:    req.ClientID,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		Audience:    s2s.AudienceOpen,
		Scopes:      scopes,
		TTL:         ttl,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "签发访问令牌失败",
			Data: map[string]any{"clientId": req.ClientID, "err": err.Error()},
		})
		return nil, errors.New("生成令牌失败")
	}

	l.logger.Info(model.LogMsg{
		Text: "访问令牌签发成功",
		Data: map[string]any{"clientId": req.ClientID, "styp": subjectType},
	})

	return &types.GetTokenRes{
		AccessToken: accessToken,
		ExpiresIn:   int64(ttl.Seconds()),
		TokenType:   "Bearer",
	}, nil
}
