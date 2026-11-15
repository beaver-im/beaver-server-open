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

package main

import (
	"beaver/common/etcd"
	commonMiddleware "beaver/common/middleware/http"
	"beaver/utils/beaverlog"
	"flag"
	"fmt"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/config"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/handler"
	wssvc "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"net/http"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/open.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	beaverlog.InitFromConf(c.RestConf.ServiceConf)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	server.Use(commonMiddleware.TraceMiddleware)

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// 开发者控制台面（原 open_portal 独立进程）：/api/open_portal/* 与开放面同进程，
	// 由 routes_portal.go 自带 DeveloperAuth + RequireDeveloper 中间件分组鉴权。
	handler.RegisterPortalHandlers(server, ctx)

	// S2S 内部编排面（供 A 主体核心服务调用开放能力）：换票端点不挂 Bearer 中间件，
	// 业务端点挂 InternalToken 验签。
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/internal/token",
			Handler: handler.TokenHandler(c),
		},
	})
	handler.RegisterS2SHandlers(server, ctx)

	// 启动机器人事件消费者：chat_rpc 把 IM 事件投到 ws_bot_push_topic，
	// 本服务消费后推给持有该机器人长连接的实例。
	if ctx.RocketMQ != nil {
		mqConsumer := wssvc.NewMqConsumerLogic(ctx)
		go func() {
			if err := mqConsumer.StartConsumer(); err != nil {
				fmt.Printf("机器人事件消费者启动失败: %v\n", err)
			}
		}()
	}

	etcd.DeliveryAddress(c.Etcd, c.Name+"_api", fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
