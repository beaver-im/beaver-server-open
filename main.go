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

// Package main beaver-open 独立仓数据库初始化入口。
//
// 用法：go run main.go -db
//
// 只做建库、表结构初始化与默认应用种子，不承载任何业务启停逻辑；
// open_api / open_rpc 进程启动均不跑迁移与种子。
package main

import (
	"flag"
	"fmt"

	"github.com/beaver-im/beaver-server-open/database"
	"github.com/beaver-im/beaver-server-open/database/seed"
)

const openDSN = "root:123456@tcp(127.0.0.1:3306)/beaver_open?charset=utf8mb4&parseTime=True&loc=Local"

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

	db, err := database.RunMigrations(openDSN)
	if err != nil {
		fmt.Printf("beaver_open 表结构生成失败: %v\n", err)
		return
	}
	fmt.Println("beaver_open 表结构生成成功")

	if err := seed.InitQuickLoginApp(db); err != nil {
		fmt.Printf("beaver_open 默认应用种子失败: %v\n", err)
		return
	}
	fmt.Println("所有库表结构生成完成")
}
