/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package domain

import (
	"context"
	"errors"
	"fmt"

	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog/model"
	uuidUtil "github.com/beaver-im/beaver-server-open/utils/uuid"
	"gorm.io/gorm"
)

// botPublicWebhookPath 群机器人对外 webhook 路径（开放平台 bot_public）。
const botPublicWebhookPath = "/beaver-open/api/open/bot_public/v1/send"

func CreateBot(ctx context.Context, db *gorm.DB, in *CreateBotReq) (*CreateBotRes, error) {
	logger := beaverlog.New("create_bot", ctx)
	if in.BotId == "" {
		return nil, fmt.Errorf("bot_id 不能为空")
	}
	if in.OwnerId == "" {
		return nil, fmt.Errorf("owner_id 不能为空")
	}

	visibility := in.Visibility
	if visibility == "" {
		visibility = botmodels.BotVisibilityPrivate
	}

	webhookToken := uuidUtil.NewV4().String()
	signatureSecret := uuidUtil.NewV4().String()

	// 未传头像用默认机器人头像；GORM 对带 default 标签的字段会跳过零值，
	// 这里显式兜底，保证不依赖 AutoMigrate 是否同步了列默认值。
	avatar := in.Avatar
	if avatar == "" {
		avatar = botmodels.DefaultBotAvatar
	}

	bot := &botmodels.OpenBot{
		OwnerID:          in.OwnerId,
		BotID:            in.BotId,
		Name:             in.Name,
		Avatar:           avatar,
		Description:      in.Description,
		Token:            webhookToken,
		Visibility:       visibility,
		Status:           botmodels.BotStatusUnpublished, // 创建即草稿，发布后才对 IM 侧生效
		SignatureEnabled: 1,
		SignatureSecret:  signatureSecret,
		Security:         botmodels.OpenBotSecurity{},
	}

	if err := db.Create(bot).Error; err != nil {
		logger.Error(model.LogMsg{
			Text: "创建 Bot 记录失败",
			Data: map[string]interface{}{"err": err.Error()},
		})
		return nil, fmt.Errorf("创建 Bot 记录失败")
	}

	return &CreateBotRes{
		Id:              uint32(bot.ID),
		BotId:           in.BotId,
		Avatar:          avatar,
		WebhookUrl:      botPublicWebhookPath,
		Token:           webhookToken,
		SignatureSecret: signatureSecret,
	}, nil
}

func DeleteBot(ctx context.Context, db *gorm.DB, in *DeleteBotReq) (*DeleteBotRes, error) {
	if in.BotId == "" {
		return nil, errors.New("bot_id 不能为空")
	}

	result := db.Where("bot_id = ?", in.BotId).Delete(&botmodels.OpenBot{})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("机器人不存在")
	}

	_ = db.Where("bot_id = ?", in.BotId).Delete(&botmodels.OpenBotMember{})

	return &DeleteBotRes{}, nil
}

func ListBots(ctx context.Context, db *gorm.DB, in *ListBotsReq) (*ListBotsRes, error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	query := db.Model(&botmodels.OpenBot{})
	if in.OwnerUserId != "" {
		query = query.Where("owner_id = ?", in.OwnerUserId)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		query = query.Where("bot_id LIKE ? OR user_id LIKE ? OR name LIKE ?", like, like, like)
	}
	// status < 0 表示全部（管理端默认 -1）；0 禁用，1 启用
	if in.Status >= 0 {
		query = query.Where("status = ?", in.Status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var rows []botmodels.OpenBot
	offset := int((page - 1) * pageSize)
	if err := query.Order("id DESC").Offset(offset).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, err
	}

	list := make([]BotItem, 0, len(rows))
	for i := range rows {
		bot := &rows[i]
		list = append(list, BotItem{
			Id:               uint32(bot.ID),
			BotId:            bot.BotID,
			UserId:           bot.UserID,
			OwnerId:          bot.OwnerID,
			Name:             bot.Name,
			Visibility:       bot.Visibility,
			Status:           int32(bot.Status),
			SignatureEnabled: int32(bot.SignatureEnabled),
			CreatedAt:        bot.CreatedAt.UnixMilli(),
		})
	}
	return &ListBotsRes{Total: total, List: list}, nil
}

func ResetBotSecret(ctx context.Context, db *gorm.DB, in *ResetBotSecretReq) (*ResetBotSecretRes, error) {
	if in.BotId == "" {
		return nil, errors.New("bot_id 不能为空")
	}

	var bot botmodels.OpenBot
	if err := db.Where("bot_id = ?", in.BotId).First(&bot).Error; err != nil {
		return nil, errors.New("机器人不存在")
	}

	secret := uuidUtil.NewV4().String()
	if err := db.Model(&bot).Updates(map[string]interface{}{
		"signature_enabled": 1,
		"signature_secret":  secret,
	}).Error; err != nil {
		return nil, errors.New("重置密钥失败")
	}

	return &ResetBotSecretRes{
		SignatureSecret: secret,
	}, nil
}

func UpdateBot(ctx context.Context, db *gorm.DB, in *UpdateBotReq) (*UpdateBotRes, error) {
	if in.BotId == "" {
		return nil, errors.New("botId 不能为空")
	}

	var bot botmodels.OpenBot
	if err := db.Where("bot_id = ?", in.BotId).First(&bot).Error; err != nil {
		return nil, errors.New("机器人不存在")
	}

	updates := map[string]interface{}{}
	if in.Visibility != "" {
		updates["visibility"] = in.Visibility
	}
	if in.SignatureEnabled == 0 || in.SignatureEnabled == 1 {
		updates["signature_enabled"] = in.SignatureEnabled
	}
	// 状态只认 1已发布 / 2未发布；发布态变更走 SetBotStatus 联动 IM 账号。
	if in.Status == botmodels.BotStatusPublished || in.Status == botmodels.BotStatusUnpublished {
		updates["status"] = in.Status
	}
	if in.Security != nil {
		security := botmodels.OpenBotSecurity{
			KeywordsEnabled:    in.Security.KeywordsEnabled,
			IPWhitelistEnabled: in.Security.IpWhitelistEnabled,
		}
		if in.Security.KeywordsEnabled {
			security.Keywords = in.Security.Keywords
		}
		if in.Security.IpWhitelistEnabled {
			security.IPWhitelist = in.Security.IpWhitelist
		}
		updates["security"] = security
	}

	if len(updates) == 0 {
		return &UpdateBotRes{}, nil
	}
	if err := db.Model(&bot).Updates(updates).Error; err != nil {
		return nil, errors.New("更新机器人失败")
	}
	return &UpdateBotRes{}, nil
}
