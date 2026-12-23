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

package main

import (
	"flag"
	"fmt"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/config"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/handler"
	wssvc "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/commonconfig"
	"github.com/beaver-im/beaver-server-open/common/etcd"
	commonMiddleware "github.com/beaver-im/beaver-server-open/common/middleware/http"
	"github.com/beaver-im/beaver-server-open/utils/beaverlog"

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

	// 机器面同样由 .api 声明（group=machine）：换票端点不挂 Bearer，
	// 其余能力挂 JwtS2s 验签，全部随 RegisterHandlers 一起注册。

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

	etcd.DeliveryAddress(c.Etcd.Addrs(), c.Etcd.User, c.Etcd.Pass, commonconfig.HTTPDiscoveryName(c.Name), fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
