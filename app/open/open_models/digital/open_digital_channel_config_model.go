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

package digital

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

// OpenDigitalChannelConfig 数字伙伴的「渠道参数」(非 AI 大脑编排)。
//
// 只放渠道对接所需的参数,例如 external 模式的 callbackUrl;
// 人设/模型/工具/MCP/工作流配置一律在 AI 服务 agents 表,由 OpenDigital.AgentID 引用,
// open 侧不再保存任何提示词/工具/工作流等大脑编排 JSON。
// builtin/workflow 模式不需要渠道参数,可不建行。
type OpenDigitalChannelConfig struct {
	gorm.Model
	DigitalID      string          `gorm:"column:digital_id;type:varchar(64);uniqueIndex;not null;comment:数字伙伴ID（OpenDigital.DigitalID）"`
	ExternalConfig *ExternalConfig `gorm:"column:external_config;type:json" json:"externalConfig,omitempty"` // 仅 external 渠道参数
}

func (OpenDigitalChannelConfig) TableName() string { return "open_digital_channel_config" }

// ExternalConfig 长链接模式渠道参数（Runtime=external）。
// 注意:这里不是 LLM 编排配置,只是外部 agent 回调地址等渠道对接参数。
type ExternalConfig struct {
	CallbackURL    string `json:"callbackUrl,omitempty"`    // webhook 回调地址（无长连接时投递到此）
	CallbackSecret string `json:"callbackSecret,omitempty"` // webhook 签名密钥（HMAC-SHA256，保存时自动生成）
}

func (c *ExternalConfig) Scan(val any) error {
	bytes, ok := val.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, c)
}
func (c ExternalConfig) Value() (driver.Value, error) { return json.Marshal(c) }
