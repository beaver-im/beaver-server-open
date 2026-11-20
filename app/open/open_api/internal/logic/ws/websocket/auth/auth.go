/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package auth

import (
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/utils"

	"gorm.io/gorm"
)

// DigitalIdentity 外接数字伙伴建连鉴权结果。
type DigitalIdentity struct {
	DigitalKey string // 外接凭据 DigitalKey
	DigitalID  string // 平台主键 UUID（连接注册、心跳、事件路由用）
	UserID     string // IM 工号 A100000（消息收发、会话成员比对用）；未申请为空
}

// VerifyDigitalToken 校验建连凭据：ticket → OpenDigitalToken.DigitalID → 数字伙伴，再校验 DigitalKey 匹配。
func VerifyDigitalToken(db *gorm.DB, digitalKey, ticket string) (*DigitalIdentity, error) {
	if digitalKey == "" {
		return nil, errors.New("缺少 digitalKey")
	}
	if ticket == "" {
		return nil, errors.New("缺少 ticket")
	}

	token, err := utils.ValidateDigitalAccessToken(db, ticket)
	if err != nil {
		return nil, err
	}

	// 令牌关联一级主键 DigitalID，回查伙伴后校验 DigitalKey 与建连凭据匹配。
	partner, err := utils.LoadDigitalByDigitalID(db, token.DigitalID)
	if err != nil {
		return nil, err
	}
	if partner.DigitalKey != digitalKey {
		return nil, errors.New("ticket 与 digitalKey 不匹配")
	}
	if err := utils.RequireDigitalEnabled(partner); err != nil {
		return nil, err
	}
	if partner.UserID == "" {
		return nil, errors.New("该数字伙伴尚未申请工号，无法建立长连接")
	}

	return &DigitalIdentity{DigitalKey: digitalKey, DigitalID: partner.DigitalID, UserID: partner.UserID}, nil
}
