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

package bot_public

import (
	"github.com/beaver-im/beaver-server-open/remote/message"
	messagetype "github.com/beaver-im/beaver-server-open/types/remote/message"
	"github.com/beaver-im/beaver-server-open/remote/relation"
	relationtype "github.com/beaver-im/beaver-server-open/types/remote/relation"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"time"

	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
)

type BotSendLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 推送机器人发送消息到群（第三方服务如 Jenkins/GitLab 调用此接口）
func NewBotSendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BotSendLogic {
	return &BotSendLogic{
		ctx:    ctx,
		logger: beaverlog.New("bot_send", ctx),
		svcCtx: svcCtx,
	}
}

func (l *BotSendLogic) BotSend(req *types.BotSendReq, clientIP string) (resp *types.BotSendRes, err error) {
	// 1. 根据 Token 查询机器人信息
	var bot botmodels.OpenBot
	if err := l.svcCtx.DB.Where("token_hash = ?", req.Token).First(&bot).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "BotSend 查询机器人失败", Data: map[string]interface{}{"token": req.Token, "err": err.Error()}})
		return nil, fmt.Errorf("invalid token")
	}

	// 2. 校验发布状态：草稿态（未发布）不对 IM 侧生效，不能推送。
	if bot.Status != botmodels.BotStatusPublished {
		return nil, fmt.Errorf("bot not published")
	}

	// 2.1 校验工号：BotID 是平台 UUID，IM 里真正存在的是 user_id（工号）。
	// 未申请工号的机器人不在任何群里，也就无处可推。
	if bot.UserID == "" {
		return nil, fmt.Errorf("bot has no work id, apply one in settings first")
	}

	// 3. 安全校验（如果启用了签名校验）
	if bot.SignatureEnabled == 1 {
		if req.Timestamp == 0 || req.Sign == "" {
			return nil, fmt.Errorf("timestamp and sign are required")
		}

		// 校验时间戳（1小时有效期）
		now := time.Now().UnixMilli()
		if now-req.Timestamp > 3600000 {
			return nil, fmt.Errorf("timestamp expired")
		}

		// 验证签名：HMAC-SHA256 + Base64
		expectedSign := generateSignature(req.Timestamp, bot.SignatureSecret)
		if req.Sign != expectedSign {
			l.logger.Error(model.LogMsg{Text: "BotSend 签名校验失败", Data: map[string]interface{}{"received": req.Sign, "expected": expectedSign}})
			return nil, fmt.Errorf("invalid signature")
		}
	}

	// 4. 校验关键词（如果启用了关键词校验）
	if bot.Security.KeywordsEnabled && len(bot.Security.Keywords) > 0 {
		// 获取消息内容用于关键词匹配
		content := ""
		switch req.MsgType {
		case "text":
			if req.Text != nil {
				content = req.Text.Content
			}
		case "markdown":
			if req.Markdown != nil {
				content = req.Markdown.Content
			}
		}

		// 检查是否包含任一关键词
		hasKeyword := false
		for _, keyword := range bot.Security.Keywords {
			if content != "" && contains(content, keyword) {
				hasKeyword = true
				break
			}
		}
		if !hasKeyword {
			return nil, fmt.Errorf("message does not contain required keywords")
		}
	}

	// 5. 校验 IP 白名单（如果启用了 IP 白名单）
	if bot.Security.IPWhitelistEnabled && len(bot.Security.IPWhitelist) > 0 {
		if clientIP == "" {
			return nil, fmt.Errorf("client ip required")
		}
		host := strings.TrimSpace(clientIP)
		if h, _, splitErr := net.SplitHostPort(host); splitErr == nil {
			host = h
		}
		allowed := false
		for _, item := range bot.Security.IPWhitelist {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if item == host || item == clientIP {
				allowed = true
				break
			}
		}
		if !allowed {
			l.logger.Error(model.LogMsg{Text: "BotSend IP 不在白名单", Data: map[string]interface{}{"client": host, "bot_id": bot.BotID}})
			return nil, fmt.Errorf("ip not in whitelist")
		}
	}

	// 6. 构建 chat_rpc 的消息对象
	msg := &messagetype.Msg{}
	atUserIds := []string{}

	allowedBotMsgTypes := map[string]bool{
		"text":     true,
		"markdown": true,
		"link":     true,
	}
	if !allowedBotMsgTypes[req.MsgType] {
		return nil, fmt.Errorf("unsupported msgType: %s", req.MsgType)
	}

	// 根据消息类型构建不同的消息内容
	switch req.MsgType {
	case "text":
		if req.Text == nil {
			return nil, fmt.Errorf("text content is required")
		}
		msg.Type = 1 // 文本消息
		msg.TextMsg = &messagetype.TextMsg{
			Content: req.Text.Content,
		}
		if req.Text.At != nil {
			atUserIds = req.Text.At.AtUserIDs
		}

	case "markdown":
		if req.Markdown == nil {
			return nil, fmt.Errorf("markdown content is required")
		}
		msg.Type = 13 // Markdown 消息
		msg.MarkdownMsg = &messagetype.MarkdownMsg{
			Title:   req.Markdown.Title,
			Content: req.Markdown.Content,
		}
		if req.Markdown.At != nil {
			atUserIds = req.Markdown.At.AtUserIDs
		}

	case "image":
		if req.Image == nil {
			return nil, fmt.Errorf("image content is required")
		}
		msg.Type = 2 // 图片消息
		msg.ImageMsg = &messagetype.ImageMsg{
			FileUrl: req.Image.URL,
			Width:   int32(req.Image.Width),
			Height:  int32(req.Image.Height),
		}

	case "video":
		if req.Video == nil {
			return nil, fmt.Errorf("video content is required")
		}
		msg.Type = 3 // 视频消息
		msg.VideoMsg = &messagetype.VideoMsg{
			FileUrl:      req.Video.URL,
			Width:        int32(req.Video.Width),
			Height:       int32(req.Video.Height),
			Duration:     int32(req.Video.Duration),
			ThumbnailUrl: req.Video.ThumbnailURL,
		}

	case "file":
		if req.File == nil {
			return nil, fmt.Errorf("file content is required")
		}
		msg.Type = 4 // 文件消息
		msg.FileMsg = &messagetype.FileMsg{
			FileUrl:  req.File.URL,
			FileName: req.File.FileName,
			Size:     req.File.FileSize,
			MimeType: req.File.MimeType,
		}

	case "voice":
		if req.Voice == nil {
			return nil, fmt.Errorf("voice content is required")
		}
		msg.Type = 5 // 语音消息
		msg.VoiceMsg = &messagetype.VoiceMsg{
			FileUrl:  req.Voice.URL,
			Duration: int32(req.Voice.Duration),
			Size:     req.Voice.FileSize,
		}

	case "audioFile", "audio_file":
		if req.AudioFile == nil {
			return nil, fmt.Errorf("audio file content is required")
		}
		msg.Type = 8 // 音频文件消息
		msg.AudioFileMsg = &messagetype.AudioFileMsg{
			FileUrl:  req.AudioFile.URL,
			FileName: req.AudioFile.FileName,
			Duration: int32(req.AudioFile.Duration),
			Size:     req.AudioFile.FileSize,
		}

	case "emoji":
		if req.Emoji == nil {
			return nil, fmt.Errorf("emoji content is required")
		}
		msg.Type = 6 // 表情消息
		msg.EmojiMsg = &messagetype.EmojiMsg{
			FileUrl: req.Emoji.URL,
			Width:   req.Emoji.Width,
			Height:  req.Emoji.Height,
		}

	case "notification":
		if req.Notification == nil {
			return nil, fmt.Errorf("notification content is required")
		}
		msg.Type = 7 // 通知消息
		msg.NotificationMsg = &messagetype.NotificationMsg{
			Type:   req.Notification.Type,
			Actors: req.Notification.Actors,
		}

	case "call":
		if req.Call == nil {
			return nil, fmt.Errorf("call content is required")
		}
		msg.Type = 9 // 通话消息
		msg.CallMsg = &messagetype.CallMsg{
			RoomID:   req.Call.RoomID,
			CallType: req.Call.CallType,
			Status:   req.Call.Status,
			Duration: req.Call.Duration,
		}

	case "withdraw":
		if req.Withdraw == nil {
			return nil, fmt.Errorf("withdraw content is required")
		}
		msg.Type = 10 // 撤回消息
		msg.TargetMsgID = req.Withdraw.OriginMsgID

	case "reply":
		if req.Reply == nil {
			return nil, fmt.Errorf("reply content is required")
		}
		if req.Reply.OriginMsgID == "" {
			return nil, fmt.Errorf("reply originMsgId is required")
		}
		replyBody := &messagetype.Msg{}
		switch req.Reply.MsgType {
		case "text", "":
			replyBody.Type = 1
			replyBody.TextMsg = &messagetype.TextMsg{Content: req.Reply.Content}
		case "markdown":
			replyBody.Type = 13
			replyBody.MarkdownMsg = &messagetype.MarkdownMsg{Content: req.Reply.Content}
		default:
			return nil, fmt.Errorf("unsupported reply msgType: %s", req.Reply.MsgType)
		}
		originSnap := &messagetype.Msg{
			Type:    1,
			TextMsg: &messagetype.TextMsg{Content: "[消息]"},
		}
		msg.Type = 11
		msg.ReplyMsg = &messagetype.ReplyMsg{
			OriginMsgID: req.Reply.OriginMsgID,
			OriginMsg:   originSnap,
			ReplyMsg:    replyBody,
		}

	case "forward":
		if req.Forward == nil {
			return nil, fmt.Errorf("forward content is required")
		}
		msg.Type = 12 // 转发消息
		msg.ForwardMsg = &messagetype.ForwardMsg{
			Title:    req.Forward.Title,
			RecordID: req.Forward.RecordID,
			Count:    req.Forward.Count,
		}

	case "link":
		if req.Link == nil {
			return nil, fmt.Errorf("link content is required")
		}
		msg.Type = 14 // 链接卡片消息
		msg.LinkMsg = &messagetype.LinkMsg{
			Url:      req.Link.URL,
			Title:    req.Link.Title,
			Desc:     req.Link.Desc,
			ImageUrl: req.Link.ImageURL,
		}

	default:
		return nil, fmt.Errorf("unsupported message type: %s", req.MsgType)
	}

	// 设置 @ 用户列表
	msg.AtUserIDs = atUserIds

	groupRes, err := relation.GetUserGroupIDsApi(l.ctx, nil, &relationtype.GetUserGroupIDsReq{UserID: bot.UserID})
	if err != nil || groupRes == nil || len(groupRes.GroupIDs) == 0 {
		return nil, fmt.Errorf("bot is not in any group")
	}

	var lastMessageID string
	var lastSendTime int64
	for _, groupID := range groupRes.GroupIDs {
		if msg.ReplyMsg != nil {
			getRes, getErr := message.GetChatMessageApi(l.ctx, nil, &messagetype.GetChatMessageReq{
				ConversationID: "group_" + groupID,
				MessageID:      msg.ReplyMsg.OriginMsgID,
			})
			if getErr == nil && getRes != nil && getRes.Found && getRes.Msg != nil {
				msg.ReplyMsg.OriginMsg = getRes.Msg
			}
		}

		messageId := fmt.Sprintf("bot_%d_%d", bot.ID, time.Now().UnixNano())
		chatRes, sendErr := message.SendMsgApi(l.ctx, nil, &messagetype.SendMsgReq{
			UserID:         bot.UserID,
			ConversationID: "group_" + groupID,
			MessageID:      messageId,
			Msg:            msg,
			DeviceID:       "webhook",
		})
		if sendErr != nil {
			l.logger.Error(model.LogMsg{Text: "BotSend 调用 chat_rpc 发送消息失败", Data: map[string]interface{}{"groupId": groupID, "err": sendErr.Error()}})
			continue
		}
		lastMessageID = chatRes.MessageID
		lastSendTime = parseTime(chatRes.CreatedAt)
		l.logger.Info(model.LogMsg{
			Text: "Bot推送成功",
			Data: map[string]interface{}{
				"botId":     bot.BotID,
				"groupId":   groupID,
				"messageId": chatRes.MessageID,
				"msgType":   req.MsgType,
			},
		})
	}
	if lastMessageID == "" {
		return nil, fmt.Errorf("failed to send message")
	}

	return &types.BotSendRes{
		MessageID: lastMessageID,
		SendTime:  lastSendTime,
	}, nil
}

// contains 检查字符串是否包含子串（简单实现）
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// parseTime 解析时间字符串为毫秒时间戳
func parseTime(timeStr string) int64 {
	t, err := time.Parse("2006-01-02 15:04:05", timeStr)
	if err != nil {
		return time.Now().UnixMilli()
	}
	return t.UnixMilli()
}

// generateSignature 生成签名（HMAC-SHA256 + Base64）
// 签名字符串 = timestamp + "\n" + secret
func generateSignature(timestamp int64, secret string) string {

	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stringToSign))
	signature := mac.Sum(nil)
	return base64.StdEncoding.EncodeToString(signature)
}
