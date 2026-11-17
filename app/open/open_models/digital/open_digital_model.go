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

package digital

import "gorm.io/gorm"

const (
	DigitalRuntimeBuiltin  = "builtin"  // 内置大脑：绑 Agent,IM + AI 服务跑编排
	DigitalRuntimeExternal = "external" // 长链接：对接外部 agent(龙虾等),走 WebSocket 转发,可不绑 Agent
	DigitalRuntimeWorkflow = "workflow" // 工作流：绑 runtime=workflow 的 Agent
)

const (
	DigitalVisibilityPrivate = "private" // 仅管理员可搜到
	DigitalVisibilityPartial = "partial" // 指定人可搜到（role=admin|viewer）
	DigitalVisibilityPublic  = "public"  // 全 IM 用户可搜到
)

const (
	// 发布状态：未发布是草稿，只有创建者（及其管理员）看得见，外接侧换不到 token；
	// 发布后才对 IM 侧生效。全库统一 1 已发布 / 2 未发布，禁止用 0。
	DigitalStatusPublished   = 1
	DigitalStatusUnpublished = 2
)

const (
	DigitalSourceSystem = "system" // 管理后台创建的系统数字伙伴
	DigitalSourceOpen   = "open"   // 开放平台创建
)

// OpenDigital 数字伙伴渠道身份（只存身份/ACL/凭证/引用,不存任何 AI 大脑编排字段）。
//
// DigitalID = UserModel.UserID；名字/头像/简介只在 UserModel,本表不存展示字段。
// AgentID = 所绑 Agent.agent_id:builtin/workflow 必填且 Runtime 必须与 Agent.runtime 一致;
//
//	external 可为空(外部自己跑大脑)。
//
// 人设/模型/工具/MCP/工作流配置统一在 AI 服务 agents 表,open 侧只按 agent_id 引用,
// 渠道特有参数(external callbackUrl 等)落 open_digital_channel_config。
type OpenDigital struct {
	gorm.Model
	DigitalID string `gorm:"column:digital_id;type:varchar(64);uniqueIndex;not null;comment:数字伙伴 UserModel.UserID"`
	OwnerID   string `gorm:"column:owner_id;type:varchar(64);index;not null;comment:创建者用户ID"`

	AgentID string `gorm:"column:agent_id;type:varchar(64);not null;default:'';comment:所绑 Agent.agent_id;external 可为空"`
	Runtime string `gorm:"type:varchar(16);not null;comment:builtin|external|workflow"`

	// DigitalKey 仅 external 非空,服务端生成（dig_<uuid>,唯一性由生成保证）；builtin 为空串,故不建 uniqueIndex。
	DigitalKey    string `gorm:"column:digital_key;type:varchar(64);index;not null;default:'';comment:外接 DigitalKey dig_xxx"`
	DigitalSecret string `gorm:"column:digital_secret_hash;type:varchar(128);not null;default:'';comment:外接 DigitalSecret 哈希"`

	Visibility string `gorm:"type:varchar(16);not null;index;comment:private|partial|public"`
	Status     int    `gorm:"column:status;type:tinyint;not null;default:2;index;comment:1已发布 2未发布"`
	Source     string `gorm:"column:source;type:varchar(16);not null;default:'open';index;comment:system系统创建 open开放平台创建"`

	// WorkID 工号：空串=未申请。非空才唯一的约束由 MySQL 生成列 work_id_unique
	// (GENERATED ALWAYS AS (NULLIF(work_id,'')) STORED) + 唯一索引保证,见 database/migrations.go。
	// WorkID 工号：空串=未申请。非空才唯一的约束由 MySQL 生成列 work_id_unique
	// (GENERATED ALWAYS AS (NULLIF(work_id,'')) STORED) + 唯一索引保证,见 database/migrations.go。
	WorkID string `gorm:"column:work_id;type:varchar(32);not null;default:'';comment:数字伙伴工号,空=未申请"`

	Version int64 `gorm:"column:version;type:bigint;not null;default:1;comment:乐观锁版本号"`
}

func (OpenDigital) TableName() string { return "open_digital" }
