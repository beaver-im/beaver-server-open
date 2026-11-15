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

	"beaver/core/coregorm"
	appmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/app"
	botmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	knowledgemodels "github.com/beaver-im/beaver-server-open/app/open/open_models/knowledge"
	oauthmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"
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
		&appmodels.OpenOAuth{},
		&oauthmodels.OpenOAuthToken{},
		&oauthmodels.OpenOAuthCode{},
		&oauthmodels.OpenOAuthQrCode{},
		&botmodels.OpenBot{},
		&botmodels.OpenBotMember{},
		&digitalmodels.OpenDigital{},
		&digitalmodels.OpenDigitalMember{},
		&digitalmodels.OpenDigitalToken{},
		&digitalmodels.OpenDigitalConfig{},
		&knowledgemodels.OpenKnowledgeSource{},
	); err != nil {
		return nil, fmt.Errorf("database: %s 迁移失败: %w", openDBName, err)
	}
	return db, nil
}
