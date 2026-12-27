/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package svc

import (
	"github.com/beaver-im/beaver-server-open/remote/notification"
	"github.com/beaver-im/beaver-server-open/remote/asset"
	"github.com/beaver-im/beaver-server-open/remote/relation"
	"github.com/beaver-im/beaver-server-open/remote/message"
	"github.com/beaver-im/beaver-server-open/remote/account"
	authcli "github.com/beaver-im/beaver-server-open/remote/auth"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/config"
	oauthmiddle "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/middle/oauth"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/middleware"
	"github.com/beaver-im/beaver-server-open/commonconfig"
	"github.com/beaver-im/beaver-server-open/core/coregorm"
	"github.com/beaver-im/beaver-server-open/core/coreredis"
	"github.com/beaver-im/beaver-server-open/core/corerocketmq"
	agentcli "github.com/beaver-im/beaver-server-open/remote/agent"
	doccli "github.com/beaver-im/beaver-server-open/remote/doc"
	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// ServiceContext open_api 单进程依赖：开放面与控制台面共用同一套连接与凭据。
type ServiceContext struct {
	Config   config.Config
	DB       *gorm.DB
	Redis    *redis.Client
	OAuth    *oauthmiddle.Qrcode
	RocketMQ *corerocketmq.Client
	// JwtS2s open 域统一验票闸门（受众 open:api）：服务票与数字伙伴票都是同一种 JWT，
	// 验签后把 sub/styp/scope 注入 context，下游据此做归属校验。转发到仓根 jwt.NewJwtS2s。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})

	// 构造期 fail-closed：S2S 密钥没配 / 注册表缺项，内部面整体不可用。
	if c.S2S.Secret == "" {
		panic("open_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("open_api S2S.Clients 未配置")
	}
	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：open 用到 A 主体五个域，解析后地址缺一就别启动（换票也走 account）。
	beaverAddrs := []struct{ name, addr string }{
		{"account", commonconfig.BeaverAccountUrl},
		{"auth", commonconfig.BeaverAuthUrl},
		{"relation", commonconfig.BeaverRelationUrl},
		{"message", commonconfig.BeaverMessageUrl},
		{"asset", commonconfig.BeaverAssetUrl},
		{"notification", commonconfig.BeaverNotificationUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("open_api RemoteProxy." + it.name + " 未配置或未发现（A 主体该域地址）")
		}
	}

	account.Init(c.Name)
	authcli.Init(c.Name)
	message.Init(c.Name)
	relation.Init(c.Name)
	asset.Init(c.Name)
	notification.Init(c.Name)
	agentcli.Init(c.Name, c.RemoteProxy.Agent.ClientSecret)
	doccli.Init(c.Name, c.RemoteProxy.Doc.ClientSecret)

	return &ServiceContext{
		Config:   c,
		DB:       mysqlDb,
		Redis:    client,
		OAuth:    oauthmiddle.NewQrcode(mysqlDb),
		RocketMQ: mqClient,
		JwtS2s:   middleware.NewJwtS2sMiddleware(c).Handle,
	}
}
