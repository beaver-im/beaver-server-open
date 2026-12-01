/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package auth

import (
	"errors"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/utils"
	"github.com/beaver-im/beaver-server-open/utils/s2s"

	"gorm.io/gorm"
)

// DigitalIdentity 外接数字伙伴建连鉴权结果。
type DigitalIdentity struct {
	DigitalKey string // 外接凭据 DigitalKey
	DigitalID  string // 平台主键 UUID（连接注册、心跳、事件路由用）
	UserID     string // IM 工号 A100000（消息收发、会话成员比对用）；未申请为空
}

// VerifyDigitalToken 校验建连凭据：ticket 是 open 域统一 JWT（styp=digital），
// 验签后从 sub 取 DigitalID，回查伙伴校验 DigitalKey 匹配。
func VerifyDigitalToken(db *gorm.DB, secret, digitalKey, ticket string) (*DigitalIdentity, error) {
	if digitalKey == "" {
		return nil, errors.New("缺少 digitalKey")
	}
	if ticket == "" {
		return nil, errors.New("缺少 ticket")
	}

	verified, err := s2s.VerifyToken(secret, s2s.AudienceOpen, ticket)
	if err != nil {
		return nil, err
	}
	if verified.SubjectType != s2s.SubjectTypeDigital {
		return nil, errors.New("需要数字伙伴访问令牌")
	}

	// 票据的 sub 即 DigitalID，回查伙伴后校验 DigitalKey 与建连凭据匹配。
	partner, err := utils.LoadDigitalByDigitalID(db, verified.SubjectID)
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
