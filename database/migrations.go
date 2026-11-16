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

// Package database 独立仓自建库迁移：建库 + 开放平台域表 AutoMigrate。
// 种子初始化由根 main.go -db 在迁移完成后显式调用 database/seed，进程启动不跑迁移。
package database

import (
	"fmt"
	"regexp"

	"github.com/beaver-im/beaver-server-open/pkg/core/coregorm"
	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"
	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	knowledgemodels "github.com/beaver-im/beaver-server-open/app/open/open_models/knowledge"
	"gorm.io/gorm"
)

const openDBName = "beaver_open"

// RunMigrations 从 yaml 的 Mysql.DataSource 解析连接信息，
// 建 beaver_open 库并迁移开放平台域全部本地表，返回已迁移的连接供种子初始化复用。
func RunMigrations(dataSource string) (*gorm.DB, error) {
	m := regexp.MustCompile(`([^@/\s]+@tcp\([^)]+\))/[^?]*`).FindStringSubmatch(dataSource)
	if m == nil {
		return nil, fmt.Errorf("database: 无法解析 Mysql.DataSource: %s", dataSource)
	}
	base := m[1]

	serverDB := coregorm.InitGorm(base + "/?charset=utf8mb4&parseTime=True&loc=Local")
	if err := serverDB.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		openDBName,
	)).Error; err != nil {
		return nil, fmt.Errorf("database: 创建 %s 失败: %w", openDBName, err)
	}
	if sqlDB, err := serverDB.DB(); err == nil {
		_ = sqlDB.Close()
	}

	db := coregorm.InitGorm(base + "/" + openDBName + "?charset=utf8mb4&parseTime=True&loc=Local")
	if err := db.AutoMigrate(
		&oauthmodels.OpenOAuth{},
		&oauthmodels.OpenOAuthToken{},
		&oauthmodels.OpenOAuthCode{},
		&oauthmodels.OpenOAuthQrCode{},
		&botmodels.OpenBot{},
		&botmodels.OpenBotMember{},
		&digitalmodels.OpenDigital{},
		&digitalmodels.OpenDigitalMember{},
		&digitalmodels.OpenDigitalToken{},
		&digitalmodels.OpenDigitalChannelConfig{},
		&knowledgemodels.OpenKnowledgeSource{},
	); err != nil {
		return nil, fmt.Errorf("database: %s 迁移失败: %w", openDBName, err)
	}

	// work_id「非空才唯一」:生成列 NULLIF(work_id,'') + 唯一索引。
	// 空串→NULL,MySQL 唯一索引允许多个 NULL;已申请工号→非空值→唯一。
	if err := migrateWorkIDUnique(db); err != nil {
		return nil, fmt.Errorf("database: work_id 唯一约束迁移失败: %w", err)
	}
	return db, nil
}

// migrateWorkIDUnique 幂等创建生成列与唯一索引(GORM tag 无法表达生成列)。
func migrateWorkIDUnique(db *gorm.DB) error {
	if err := db.Exec(
		"ALTER TABLE `open_digital` ADD COLUMN `work_id_unique` varchar(32) " +
			"GENERATED ALWAYS AS (NULLIF(work_id, '')) STORED NULL",
	).Error; err != nil && !isDuplicateColumn(err) {
		return err
	}
	if err := db.Exec(
		"CREATE UNIQUE INDEX `uk_open_digital_work_id` ON `open_digital` (`work_id_unique`)",
	).Error; err != nil && !isDuplicateIndex(err) {
		return err
	}
	return nil
}

func isDuplicateColumn(err error) bool {
	return err != nil && (regexp.MustCompile(`(?i)duplicate column`).MatchString(err.Error()) ||
		regexp.MustCompile(`(?i)1060`).MatchString(err.Error()))
}

func isDuplicateIndex(err error) bool {
	return err != nil && (regexp.MustCompile(`(?i)duplicate key`).MatchString(err.Error()) ||
		regexp.MustCompile(`(?i)1061`).MatchString(err.Error()))
}
