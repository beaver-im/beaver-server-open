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

package config

import (
	"github.com/beaver-im/beaver-server-open/commonconfig"
	"github.com/beaver-im/beaver-server-open/middleware/jwt"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config open_api 单进程配置：唯一 HTTP 进程，同时承载开放面
// /open/api/open/<group>/v1/* 与开发者控制台面 /open/api/open/developer/v1/*（后者由 DeveloperAuth 分组鉴权）。
type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	Etcd string
	// OpenRpc 本仓内 gRPC（open_api -> open_rpc），允许走 etcd。
	OpenRpc zrpc.RpcClientConf
	// RemoteProxy 唯一出站注册表：Beaver 是 A 主体 gateway_api 唯一入口，其余为其它团队。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// S2S 入站凭据：本服务的机器面（/open/api/open/machine/v1/*）是给其它团队调用的入站面，fail-closed。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]jwt.ClientEntry `json:",optional"`
	}
	RocketMQ struct {
		Addr string
	}
	WebSocket struct {
		PongWait       int
		WriteWait      int
		PingPeriod     int
		MaxMessageSize int
	}

	// 以下为开发者控制台面配置。
	Auth struct {
		AccessSecret string
		AccessExpire int
	}
	OAuth struct {
		BaseUrl string
	}
	Domain      string
	PortalOAuth struct {
		AppId string
	}
}
