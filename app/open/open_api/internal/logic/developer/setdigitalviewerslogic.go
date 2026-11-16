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
	"beaver/common/identity"
	"context"
	"errors"

	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"

	beaverlog "beaver/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

var _ = logx.WithContext

type SetDigitalViewersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewSetDigitalViewersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetDigitalViewersLogic {
	return &SetDigitalViewersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SetDigitalViewers", ctx),
	}
}

func (l *SetDigitalViewersLogic) SetDigitalViewers(req *types.SetDigitalViewersReq) (resp *types.SetDigitalViewersRes, err error) {
	if identity.UserID(l.ctx) == "" {
		return nil, errors.New("未登录")
	}
	if _, err := loadOwnedDigital(l.svcCtx.DB, identity.UserID(l.ctx), req.DigitalID); err != nil {
		return nil, err
	}

	// diff 增删：仅操作 role=viewer 行，不影响 role=admin，未变更的不动。
	tx := l.svcCtx.DB.Begin()
	if err := syncDigitalMembers(tx, req.DigitalID, digitalmodels.DigitalMemberRoleViewer, req.UserIDs, identity.UserID(l.ctx)); err != nil {
		tx.Rollback()
		return nil, errors.New("更新可见用户失败")
	}
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("更新可见用户失败")
	}
	return &types.SetDigitalViewersRes{}, nil
}
