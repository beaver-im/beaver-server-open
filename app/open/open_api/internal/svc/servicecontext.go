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
	"beaver/common/zrpc_interceptor"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	"beaver/core/corerocketmq"
	"github.com/go-redis/redis"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/config"
	oauthmiddle "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/middle/oauth"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/middleware"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/open"
	"github.com/beaver-im/beaver-server-open/commonconfig"
	beaverjwt "github.com/beaver-im/beaver-server-open/middleware/jwt"
	aicli "github.com/beaver-im/beaver-server-open/remote/ai"
	doccli "github.com/beaver-im/beaver-server-open/remote/doc"
	"github.com/beaver-im/beaver-server-open/remote/server"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

// ServiceContext open_api 单进程依赖：开放面与控制台面共用同一套连接与凭据。
type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	OAuth  *oauthmiddle.Qrcode
	// OpenRpc 本仓内 gRPC（open_api -> open_rpc），beaver_open 写模型主入口。
	OpenRpc  open.Open
	RocketMQ *corerocketmq.Client
	// InternalToken /internal/* S2S Bearer 验签闸门（受众 open:internal）。
	InternalToken rest.Middleware
	// AppSecretAuth /api/open/oauth_secret/* 应用级凭据闸门（App-Id / App-Secret）。
	AppSecretAuth rest.Middleware
	// DeveloperAuth /api/open_portal/* 需登录组的开发者 JWT 鉴权（验签 + 身份注入）。
	DeveloperAuth rest.Middleware
	// 旧声明字段保留，避免其它引用断裂（routes 已统一走 DeveloperAuth）。
	DeveloperAuthMiddleware    rest.Middleware
	RequireDeveloperMiddleware rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	mqClient := corerocketmq.InitRocketMQ(c.RocketMQ.Addr)

	// 构造期 fail-closed：S2S 密钥没配 / 注册表缺项，内部面整体不可用。
	if c.S2S.Secret == "" {
		panic("open_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("open_api S2S.Clients 未配置")
	}
	if c.RemoteProxy.Beaver.BaseURL == "" {
		panic("open_api RemoteProxy.Beaver.BaseURL 未配置（A 主体 gateway_api 唯一入口）")
	}

	// 出站 S2S：Load 灌域名，各 remote 包 Init 只灌凭据。
	commonconfig.Load(c.RemoteProxy)
	server.Init(c.RemoteProxy.Beaver.ClientID, c.RemoteProxy.Beaver.ClientSecret)
	aicli.Init(c.RemoteProxy.Ai.ClientID, c.RemoteProxy.Ai.ClientSecret)
	doccli.Init(c.RemoteProxy.Doc.ClientID, c.RemoteProxy.Doc.ClientSecret)

	openRpc := open.NewOpen(zrpc.MustNewClient(
		c.OpenRpc, zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor)))

	return &ServiceContext{
		Config:                     c,
		DB:                         mysqlDb,
		Redis:                      client,
		OAuth:                      oauthmiddle.NewQrcode(mysqlDb),
		OpenRpc:                    openRpc,
		RocketMQ:                   mqClient,
		InternalToken:              beaverjwt.NewS2S(c.S2S.Secret, "open:internal"),
		AppSecretAuth:              middleware.NewAppSecretAuthMiddleware().Handle,
		DeveloperAuth:              middleware.NewDeveloperAuthMiddleware(c.Auth.AccessSecret).Handle,
		DeveloperAuthMiddleware:    middleware.NewDeveloperAuthMiddleware(c.Auth.AccessSecret).Handle,
		RequireDeveloperMiddleware: middleware.NewRequireDeveloperMiddleware().Handle,
	}
}
