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

package svc

import (
	"github.com/beaver-im/beaver-server-open/commonconfig"

	"beaver/core/coregorm"
	"beaver/core/coreredis"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/internal/config"
	"github.com/beaver-im/beaver-server-open/remote/server"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	if c.RemoteProxy.Beaver.BaseURL == "" {
		panic("open_rpc RemoteProxy.Beaver.BaseURL 未配置（A 主体 gateway_api 唯一入口）")
	}

	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.RedisConf.Addr, c.RedisConf.Password, c.RedisConf.Db)

	// 出站 S2S：Load 灌域名，各 remote 包 Init 只灌凭据。
	// logic 直接用包级函数（server.UserListInfo / ai.CreateAgentApp），svc 不持有任何客户端。
	commonconfig.Load(c.RemoteProxy)
	server.Init(c.RemoteProxy.Beaver.ClientID, c.RemoteProxy.Beaver.ClientSecret)

	return &ServiceContext{
		Config: c,
		Redis:  client,
		DB:     mysqlDb,
	}
}
