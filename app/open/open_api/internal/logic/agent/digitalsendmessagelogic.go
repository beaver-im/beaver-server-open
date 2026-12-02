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
	"github.com/beaver-im/beaver-server-open/remote/message"
	messagetype "github.com/beaver-im/beaver-server-open/types/remote/message"
	"context"
	"errors"
	"fmt"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type DigitalSendMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewDigitalSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DigitalSendMessageLogic {
	return &DigitalSendMessageLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("digital_send_message", ctx)}
}

func (l *DigitalSendMessageLogic) DigitalSendMessage(req *types.DigitalSendMessageReq) (resp *types.DigitalSendMessageRes, err error) {
	// 身份来自 JwtS2s 验签后的票据（styp=digital，sub=DigitalID），不再二次查 token 表。
	digital, err := resolveVerifiedDigital(l.ctx, l.svcCtx)
	if err != nil {
		return nil, err
	}

	if req.ConversationID == "" || req.Content == "" {
		return nil, errors.New("conversationId 和 content 不能为空")
	}

	msgType := req.MsgType
	if msgType == "" {
		msgType = "text"
	}
	replyBody, err := buildDigitalChatMsg(msgType, req.Content)
	if err != nil {
		return nil, err
	}
	msg := replyBody
	if req.ReplyMsgID != "" {
		originSnap := &messagetype.Msg{
			Type:    1,
			TextMsg: &messagetype.TextMsg{Content: "[消息]"},
		}
		getRes, getErr := message.GetChatMessageApi(l.ctx, nil, &messagetype.GetChatMessageReq{
			ConversationID: req.ConversationID,
			MessageID:      req.ReplyMsgID,
		})
		if getErr == nil && getRes != nil && getRes.Found && getRes.Msg != nil {
			originSnap = getRes.Msg
		}
		msg = &messagetype.Msg{
			Type: 11,
			ReplyMsg: &messagetype.ReplyMsg{
				OriginMsgID: req.ReplyMsgID,
				OriginMsg:   originSnap,
				ReplyMsg:    replyBody,
			},
		}
	}

	if digital.UserID == "" {
		return nil, errors.New("该数字伙伴尚未申请工号，无法发送消息")
	}
	messageID := fmt.Sprintf("digital_%s_%d", digital.UserID, time.Now().UnixNano())
	chatRes, err := message.SendMsgApi(l.ctx, nil, &messagetype.SendMsgReq{
		UserID:         digital.UserID,
		ConversationID: req.ConversationID,
		MessageID:      messageID,
		Msg:            msg,
		DeviceID:       "open_digital",
	})
	if err != nil {
		return nil, err
	}

	return &types.DigitalSendMessageRes{
		MessageID: chatRes.MessageID,
		SendTime:  time.Now().Unix(),
	}, nil
}

func buildDigitalChatMsg(msgType, content string) (*messagetype.Msg, error) {
	switch msgType {
	case "text", "":
		return &messagetype.Msg{
			Type:    1,
			TextMsg: &messagetype.TextMsg{Content: content},
		}, nil
	case "markdown":
		return &messagetype.Msg{
			Type: 13,
			MarkdownMsg: &messagetype.MarkdownMsg{
				Content: content,
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported msgType: %s", msgType)
	}
}
