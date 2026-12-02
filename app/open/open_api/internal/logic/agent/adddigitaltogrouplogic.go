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

package agent

import (
	"github.com/beaver-im/beaver-server-open/remote/relation"
	relationtype "github.com/beaver-im/beaver-server-open/types/remote/relation"
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/openevent"
)

type AddDigitalToGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewAddDigitalToGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddDigitalToGroupLogic {
	return &AddDigitalToGroupLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("add_digital_to_group", ctx)}
}

func (l *AddDigitalToGroupLogic) AddDigitalToGroup(req *types.AddDigitalToGroupReq) (resp *types.AddDigitalToGroupRes, err error) {
	if req.GroupID == "" {
		return nil, errors.New("groupId 不能为空")
	}

	// 身份来自 JwtS2s 验签后的票据（styp=digital，sub=DigitalID），不再二次查 token 表。
	digital, err := resolveVerifiedDigital(l.ctx, l.svcCtx)
	if err != nil {
		return nil, err
	}

	groupRes, err := relation.GetGroupsListByIdsApi(l.ctx, nil, &relationtype.GetGroupsListByIdsReq{
		GroupIDs: []string{req.GroupID},
	})
	if err != nil || len(groupRes.Groups) == 0 {
		return nil, errors.New("群组不存在")
	}

	if digital.UserID == "" {
		return nil, errors.New("该数字伙伴尚未申请工号，无法加入群组")
	}
	_, err = relation.AddGroupMemberApi(l.ctx, nil, &relationtype.AddGroupMemberReq{
		GroupID:    req.GroupID,
		UserID:     digital.UserID,
		OperatedBy: digital.UserID,
	})
	if err != nil {
		return nil, err
	}

	go func() {
		body := map[string]interface{}{
			"group_id":    req.GroupID,
			"digital_id":  digital.DigitalID,
			"operator_id": digital.UserID,
		}
		if err := openevent.Push(context.Background(), l.svcCtx.RocketMQ, digital.DigitalID,
			openevent.EventIMChatMemberDigitalAdded, "group_"+req.GroupID, body); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "数字伙伴进群事件投递失败",
				Data: map[string]any{"digitalId": digital.DigitalID, "groupId": req.GroupID, "err": err.Error()},
			})
		}
	}()

	return &types.AddDigitalToGroupRes{
		DigitalID: digital.DigitalID,
	}, nil
}
