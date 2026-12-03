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
 */

package config

import (
	"github.com/beaver-im/beaver-server-open/commonconfig"
	"github.com/beaver-im/beaver-server-open/utils/s2s"

	"github.com/zeromicro/go-zero/rest"
)

// Config open_api 单进程配置：唯一 HTTP 进程，同时承载开放面
// /beaver-open/api/open/<group>/v1/* 与开发者控制台面 /beaver-open/api/open/developer/v1/*（两者都只挂 JwtS2s，外部票由网关按分组验）。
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
	// RemoteProxy 唯一出站注册表：按团队 → 服务两层登记内网直连地址，不经网关。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid）。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站凭据：本服务的机器面（/beaver-open/api/open/machine/v1/*）是给其它团队调用的入站面，fail-closed。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
	RocketMQ struct {
		Addr      string
		AccessKey string `json:",optional"`
		SecretKey string `json:",optional"`
	}

	// 以下为开发者控制台面配置。
	// Auth 本服务签发开发者票（beaver:developer），只用 Developer 槽位。
	Auth commonconfig.AuthConfigs `json:",optional"`
	// Domain 对外可访问的主站网关地址（换上传票、拼 webhook 等北向入口）。
	Domain string
	// Upload 第三平面：asset 发给本平台的产品凭据（beaver-asset-{本服务}_api，内网直连换票）。
	Upload struct {
		ClientID     string `json:",optional"`
		ClientSecret string `json:",optional"`
	}
}
