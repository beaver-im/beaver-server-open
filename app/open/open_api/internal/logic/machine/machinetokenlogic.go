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
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	s2s "github.com/beaver-im/beaver-server-open/utils/s2s"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
)

type MachineTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMachineTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineTokenLogic {
	return &MachineTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("machine_token", ctx),
	}
}

// MachineToken 机器面换票：clientId + clientSecret 换 S2S Bearer。
func (l *MachineTokenLogic) MachineToken(req *types.MachineTokenReq) (*types.MachineTokenRes, error) {
	scopes, ok := s2s.AuthenticateClient(l.svcCtx.Config.S2S.Clients, req.ClientID, req.ClientSecret)
	if !ok {
		return nil, errors.New("invalid_client")
	}
	signed, err := s2s.Issue(l.svcCtx.Config.S2S.Secret, l.svcCtx.Config.Name, req.ClientID, "open:internal", scopes, s2s.S2STTL)
	if err != nil {
		return nil, err
	}
	return &types.MachineTokenRes{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s2s.S2STTL.Seconds()),
	}, nil
}
