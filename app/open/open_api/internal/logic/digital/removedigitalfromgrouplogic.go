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

package digital

import (
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/utils"
	"github.com/beaver-im/beaver-server-open/common/openevent"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

type RemoveDigitalFromGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewRemoveDigitalFromGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveDigitalFromGroupLogic {
	return &RemoveDigitalFromGroupLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("remove_digital_from_group", ctx)}
}

func (l *RemoveDigitalFromGroupLogic) RemoveDigitalFromGroup(req *types.RemoveDigitalFromGroupReq, authorization string) (resp *types.RemoveDigitalFromGroupRes, err error) {
	if req.GroupID == "" {
		return nil, errors.New("groupId 不能为空")
	}

	token, err := utils.ValidateDigitalAccessToken(l.svcCtx.DB, authorization)
	if err != nil {
		return nil, err
	}
	digital, err := utils.ResolveDigitalFromToken(l.svcCtx.DB, token.DigitalID)
	if err != nil {
		return nil, err
	}

	if digital.UserID == "" {
		return nil, errors.New("该数字伙伴尚未申请工号，无法退出群组")
	}
	_, err = server.RemoveGroupMemberApi(l.ctx, nil, &servertype.RemoveGroupMemberReq{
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
			openevent.EventIMChatMemberDigitalRemoved, "group_"+req.GroupID, body); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "数字伙伴出群事件投递失败",
				Data: map[string]any{"digitalId": digital.DigitalID, "groupId": req.GroupID, "err": err.Error()},
			})
		}
	}()

	return &types.RemoveDigitalFromGroupRes{
		Success: true,
	}, nil
}
