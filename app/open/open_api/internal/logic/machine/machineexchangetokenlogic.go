/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package machine

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/domain"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
)

type MachineExchangeTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMachineExchangeTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineExchangeTokenLogic {
	return &MachineExchangeTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("machine_exchangetoken", ctx),
	}
}

// MachineExchangeToken 用授权码换取用户 Token。
func (l *MachineExchangeTokenLogic) MachineExchangeToken(req *types.MachineExchangeTokenReq) (*types.MachineExchangeTokenRes, error) {
	out, err := domain.ExchangeToken(l.ctx, l.svcCtx.DB, &domain.ExchangeTokenReq{
		OauthId: req.OauthID,
		Code:    req.Code,
	})
	if err != nil {
		return nil, err
	}
	return &types.MachineExchangeTokenRes{
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresIn:    out.ExpiresIn,
		TokenType:    out.TokenType,
		UserID:       out.UserId,
	}, nil
}
