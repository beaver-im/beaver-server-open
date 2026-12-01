/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * beaver-server-header-v1
 */

package utils

import (
	"errors"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"gorm.io/gorm"
)

func LoadDigitalByDigitalKey(db *gorm.DB, digitalKey string) (*digitalmodels.OpenDigital, error) {
	if digitalKey == "" {
		return nil, errors.New("缺少 digitalKey")
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where(
		"digital_key = ? AND runtime = ?",
		digitalKey, digitalmodels.DigitalRuntimeExternal,
	).First(&partner).Error; err != nil {
		return nil, errors.New("数字伙伴不存在")
	}
	if partner.DigitalID == "" {
		return nil, errors.New("数字伙伴身份未就绪")
	}
	return &partner, nil
}

func LoadDigitalByDigitalID(db *gorm.DB, partnerID string) (*digitalmodels.OpenDigital, error) {
	if partnerID == "" {
		return nil, errors.New("缺少 digitalId")
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where("digital_id = ?", partnerID).First(&partner).Error; err != nil {
		return nil, errors.New("数字伙伴不存在")
	}
	return &partner, nil
}

func RequireDigitalEnabled(partner *digitalmodels.OpenDigital) error {
	if partner == nil {
		return errors.New("数字伙伴不存在")
	}
	if partner.Status != digitalmodels.DigitalStatusPublished {
		return errors.New("数字伙伴未发布")
	}
	return nil
}
