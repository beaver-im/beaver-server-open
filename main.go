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

// Package main beaver-open 独立仓数据库初始化入口。
//
// 用法：go run main.go -db
//
// 只做建库、表结构初始化与默认应用种子，不承载任何业务启停逻辑；
// open_api 进程启动不跑迁移与种子。
package main

import (
	"flag"
	"fmt"

	bot_models "github.com/beaver-im/beaver-server-open/app/open/open_models/bot"
	digital_models "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	knowledge_models "github.com/beaver-im/beaver-server-open/app/open/open_models/knowledge"
	oauth_models "github.com/beaver-im/beaver-server-open/app/open/open_models/oauth"
	"github.com/beaver-im/beaver-server-open/core/coregorm"
	oauthseed "github.com/beaver-im/beaver-server-open/database/oauth"
	"gorm.io/gorm"
)

const (
	// 本地初始化连接凭据：要连别的实例时自己替换这两行
	mysqlUser = "root:4N2nyJMrQkNI"
	mysqlAddr = "43.138.28.65:42718"
	// openDBName 本仓独占库（开放平台域）
	openDBName = "beaver_open"
)

// dbDSN 按库名拼出完整连接串；dbName 为空时连接实例本身（用于 CREATE DATABASE）
func dbDSN(dbName string) string {
	return fmt.Sprintf("%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", mysqlUser, mysqlAddr, dbName)
}

type Options struct {
	DB bool
}

// go run main.go -db
func main() {
	var opt Options
	flag.BoolVar(&opt.DB, "db", false, "初始化 beaver_open 库表")
	flag.Parse()

	if !opt.DB {
		return
	}

	// 建库：先连实例本身（不带库名）
	serverDB := coregorm.InitGorm(dbDSN(""))

	databases := []string{
		openDBName,
	}
	for _, name := range databases {
		if err := serverDB.Exec("CREATE DATABASE IF NOT EXISTS `" + name + "` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
			fmt.Printf("创建数据库 %s 失败: %v\n", name, err)
			return
		}
	}

	migrations := []struct {
		name string
		run  func(*gorm.DB) error
	}{
		{
			// 开放平台域：oauth / bot / digital / knowledge 同库
			name: openDBName,
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&oauth_models.OpenOAuth{},
					&oauth_models.OpenOAuthToken{},
					&oauth_models.OpenOAuthCode{},
					&oauth_models.OpenOAuthQrCode{},
					&bot_models.OpenBot{},
					&bot_models.OpenBotMember{},
					&digital_models.OpenDigital{},
					&digital_models.OpenDigitalMember{},
					&digital_models.OpenDigitalToken{},
					&digital_models.OpenDigitalChannelConfig{},
					&knowledge_models.OpenKnowledgeSource{},
				)
			},
		},
	}

	for _, m := range migrations {
		db := coregorm.InitGorm(dbDSN(m.name))
		db.Exec("SET FOREIGN_KEY_CHECKS = 0")
		if err := m.run(db); err != nil {
			fmt.Printf("%s 表结构生成失败: %v\n", m.name, err)
			return
		}
		db.Exec("SET FOREIGN_KEY_CHECKS = 1")
		fmt.Printf("%s 表结构生成成功\n", m.name)
	}

	// 种子：默认「海狸IM」OAuth 应用（凭据 + OAuth 配置同表）
	if err := oauthseed.InitDefaultApp(coregorm.InitGorm(dbDSN(openDBName))); err != nil {
		fmt.Printf("默认应用初始化失败: %v\n", err)
		return
	}
	fmt.Println("所有库表结构生成完成")
}
