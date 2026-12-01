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
	"time"

	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"
	"gorm.io/gorm"
)

func ListOpenOAuth(ctx context.Context, db *gorm.DB, in *ListOpenOAuthReq) (*ListOpenOAuthRes, error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	query := db.Model(&oauthmodels.OpenOAuth{})
	if in.OwnerUserId != "" {
		query = query.Where("owner_id = ?", in.OwnerUserId)
	}
	if in.OauthId != "" {
		query = query.Where("oauth_id = ?", in.OauthId)
	}
	// status < 0 表示全部（管理端默认 -1）；0 禁用，1 启用
	if in.Status >= 0 {
		query = query.Where("status = ?", in.Status)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var apps []oauthmodels.OpenOAuth
	offset := int((page - 1) * pageSize)
	if err := query.Order("id DESC").Offset(offset).Limit(int(pageSize)).Find(&apps).Error; err != nil {
		return nil, err
	}

	list := make([]OpenOAuthItem, 0, len(apps))
	for _, app := range apps {
		list = append(list, toOpenOAuthItem(app))
	}
	return &ListOpenOAuthRes{Total: total, List: list}, nil
}

func UpdateOpenOAuth(ctx context.Context, db *gorm.DB, in *UpdateOpenOAuthReq) (*UpdateOpenOAuthRes, error) {
	if len(in.OauthIds) == 0 {
		return nil, errors.New("oauth_ids 不能为空")
	}
	if in.Status != 0 && in.Status != 1 {
		return nil, errors.New("status 无效")
	}

	result := db.Model(&oauthmodels.OpenOAuth{}).
		Where("oauth_id IN ?", in.OauthIds).
		Update("status", in.Status)
	if result.Error != nil {
		return nil, result.Error
	}
	return &UpdateOpenOAuthRes{AffectedCount: result.RowsAffected}, nil
}

func toOpenOAuthItem(app oauthmodels.OpenOAuth) OpenOAuthItem {
	return OpenOAuthItem{
		OauthId:     app.OAuthID,
		Name:        app.Name,
		Description: app.Description,
		Icon:        app.Icon,
		OwnerUserId: app.OwnerID,
		Status:      int32(app.Status),
		CreatedAt:   time.Time(app.CreatedAt).UnixMilli(),
	}
}
