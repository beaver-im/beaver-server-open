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

// Package commonconfig 出站 S2S 端点注册表（仓级共享，五个仓内容完全一致）。
//
// RemoteProxy 是唯一的出站注册表。A 主体（beaver-server）按域登记内网直连地址，
// 不过 gateway_api —— 出站是机器到机器，机器票由被调方业务面（JwtS2s）自行校验，
// 网关只服务外部客户端（用户票），内网绕一圈只会多一跳并引入网关侧配置耦合。
// 其它团队作为并列 peer 各登记一个入口。
//
// 业务能力只有一套正常 /api/... 契约；一个调用方团队一套 ClientID/ClientSecret，
// 变的只是地址与路径，而不是身份。
//
// 只存原值：不去空白、不削末尾斜杠，拼地址的规则由调用方自己保证（多一个斜杠就是 404）。
package commonconfig

const (
	// AuthClientCredentials OAuth2 客户端凭据换票，跨团队出站的标准方式。
	AuthClientCredentials = "client_credentials"
)

// Endpoint 出站被调方 S2S 端点项：域名 + 鉴权方式 + 凭据。
//
// Auth 单独留成字段而不是隐含约定，是为了让 yaml 把「怎么鉴权」写清楚；
// 目前只有 client_credentials 一种合法值，为空按 client_credentials 处理。
type Endpoint struct {
	BaseURL      string `json:",optional"`
	Auth         string `json:",optional"`
	ClientID     string `json:",optional"`
	ClientSecret string `json:",optional"`
}

// BeaverProxy A 主体 beaver-server 的内网直连登记。
//
// beaver-server 是单体的多 api 进程，各域端口不同（account=20100、relation=20200、
// message=20300、asset=20600、notification=21000、platform=21600），所以分域登记地址；
// 凭据只有一套，换一次票（受众 core:api）即可打全部域。
type BeaverProxy struct {
	ClientID     string `json:",optional"`
	ClientSecret string `json:",optional"`

	// Account 账号/认证域 api，也是机器票的签发方（auth_public/v1/issue）。
	Account string `json:",optional"`
	// Relation 关系域 api（好友、群）。
	Relation string `json:",optional"`
	// Message 消息域 api。
	Message string `json:",optional"`
	// Asset 资源域 api（文件上传/预览）。
	Asset string `json:",optional"`
	// Notification 通知域 api。
	Notification string `json:",optional"`
	// Platform 平台域 api。
	Platform string `json:",optional"`
}

// RemoteProxy 出站 S2S 端点注册表：Beaver 是 A 主体的分域直连登记，其余是其它团队的产品整体。
//
// 一个进程只跑一个服务，用不到的 peer 在 yaml 里留空即可（全部 optional），
// 所以五个仓共用同一份类型，不会出现「A 仓有这个字段、B 仓没有」的漂移。
type RemoteProxy struct {
	// Beaver A 主体 beaver-server：各域 api 内网地址，直连不过网关。
	Beaver BeaverProxy `json:",optional"`
	// ---- 其它团队 ----
	// Ai AI 服务（beaver-ai）。
	Ai Endpoint `json:",optional"`
	// Open 开放平台（beaver-open）。
	Open Endpoint `json:",optional"`
	// Social 社交服务（beaver-social）：圈子与动态同属一个产品整体，只有一个入口。
	Social Endpoint `json:",optional"`
	// Doc 在线文档服务（beaver-server-online）。
	Doc Endpoint `json:",optional"`
}

// 各对端地址，由 Load 从服务自己的 yaml 灌入；该服务用不到的对端保持空。
var (
	// Beaver 各域 api 内网直连地址：remote/server 所有请求与换票都基于它们。
	BeaverAccountUrl      string
	BeaverRelationUrl     string
	BeaverMessageUrl      string
	BeaverAssetUrl        string
	BeaverNotificationUrl string
	BeaverPlatformUrl     string

	AiUrl     string
	OpenUrl   string
	SocialUrl string
	DocUrl    string
)

// Load 由各服务 NewServiceContext 在装配依赖前调一次，把 yaml 里的地址存进本包。
// 一个进程只跑一个服务，不存在多份 Load 交叉覆盖。
func Load(p RemoteProxy) {
	BeaverAccountUrl = p.Beaver.Account
	BeaverRelationUrl = p.Beaver.Relation
	BeaverMessageUrl = p.Beaver.Message
	BeaverAssetUrl = p.Beaver.Asset
	BeaverNotificationUrl = p.Beaver.Notification
	BeaverPlatformUrl = p.Beaver.Platform

	AiUrl = p.Ai.BaseURL
	OpenUrl = p.Open.BaseURL
	SocialUrl = p.Social.BaseURL
	DocUrl = p.Doc.BaseURL
}
