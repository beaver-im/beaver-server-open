/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package digital

import (
	"github.com/beaver-im/beaver-server-open/remote/account"
	accounttype "github.com/beaver-im/beaver-server-open/types/remote/account"
	"context"
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
)

type ApplyWorkIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewApplyWorkIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyWorkIdLogic {
	return &ApplyWorkIdLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("apply_work_id", ctx),
	}
}

// ApplyWorkId 手动申请工号：创建 IM 用户，拿到 A+6 位工号写回 OpenDigital.user_id。
// 幂等：已申请过直接返回现有工号，不重复建号。名字/头像/简介在创建时无 IM 用户，
// 落到本地表，这里一并同步过去。
func (l *ApplyWorkIdLogic) ApplyWorkId(req *types.ApplyWorkIdReq) (resp *types.ApplyWorkIdRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("未登录")
	}
	partner, err := loadOwnedDigital(l.svcCtx.DB, req.UserID, req.DigitalID)
	if err != nil {
		return nil, err
	}
	// 幂等：已有工号直接返回。
	if partner.UserID != "" {
		return &types.ApplyWorkIdRes{DigitalID: partner.DigitalID, UserID: partner.UserID}, nil
	}

	createRes, err := account.UserCreateApi(l.ctx, nil, &accounttype.UserCreateReq{
		NickName: partner.Name,
		Abstract: partner.Description,
		UserType: accounttype.UserTypeDigital,
		Source:   accounttype.SourceGroup,
	})
	if err != nil {
		return nil, errors.New("申请工号失败，请重试")
	}
	if createRes == nil || createRes.UserID == "" {
		return nil, errors.New("申请工号失败：未返回工号")
	}
	workID := createRes.UserID

	// 新建的 IM 用户默认是「正常」，这里立即置为「禁用」——数字伙伴要等发布才真正可用。
	if _, err := account.UpdateUsersStatusApi(l.ctx, nil, &accounttype.UpdateUsersStatusReq{
		UserIDs: []string{workID},
		Status:  accounttype.UserStatusDisabled,
	}); err != nil {
		l.logger.Error(model.LogMsg{Text: "禁用新申请的工号失败", Data: map[string]any{"userId": workID, "err": err.Error()}})
		return nil, errors.New("申请工号失败，请重试")
	}

	// 头像同步到 IM 用户（创建时还不存在，现在补上）。同步失败不影响工号落库，展示信息以本地表为准。
	if partner.Avatar != "" {
		_, _ = account.UserUpdateDisplayApi(l.ctx, nil, &accounttype.UserUpdateDisplayReq{
			UserID: workID,
			Avatar: partner.Avatar,
		})
	}

	if err := l.svcCtx.DB.Model(&digitalmodels.OpenDigital{}).
		Where("id = ?", partner.ID).
		Update("user_id", workID).Error; err != nil {
		return nil, errors.New("保存工号失败，请重试")
	}

	l.logger.Info(model.LogMsg{Text: "工号申请成功", Data: map[string]any{"digitalId": partner.DigitalID, "userId": workID}})
	return &types.ApplyWorkIdRes{DigitalID: partner.DigitalID, UserID: workID}, nil
}
