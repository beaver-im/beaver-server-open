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

package digitallogic

import (
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"beaver/app/account/account_models/user"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_rpc/types/open_rpc"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"github.com/google/uuid"
)

type CreateDigitalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateDigitalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateDigitalLogic {
	return &CreateDigitalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CreateDigitalLogic", ctx),
	}
}

func (l *CreateDigitalLogic) CreateDigital(in *open_rpc.CreateDigitalReq) (*open_rpc.CreateDigitalRes, error) {
	if in.Name == "" || in.OwnerId == "" {
		return nil, errors.New("名称和创建者不能为空")
	}
	if in.Runtime != digitalmodels.DigitalRuntimeBuiltin && in.Runtime != digitalmodels.DigitalRuntimeExternal {
		return nil, errors.New("runtime 无效")
	}
	if in.Source != digitalmodels.DigitalSourceSystem && in.Source != digitalmodels.DigitalSourceOpen {
		return nil, errors.New("source 无效")
	}
	visibility := in.Visibility
	if visibility == "" {
		visibility = digitalmodels.DigitalVisibilityPrivate
	}
	if visibility != digitalmodels.DigitalVisibilityPrivate &&
		visibility != digitalmodels.DigitalVisibilityPartial &&
		visibility != digitalmodels.DigitalVisibilityPublic {
		return nil, errors.New("visibility 无效")
	}

	createRes, err := server.UserCreate(l.ctx, nil, &servertype.UserCreateReq{
		NickName: in.Name,
		Abstract: in.Description,
		UserType: int32(user_models.UserTypeDigital),
		Source:   int32(user_models.SourceGroup),
	})
	if err != nil {
		return nil, errors.New("创建数字伙伴 IM 用户失败")
	}
	if in.Avatar != "" {
		_, _ = server.UserUpdateDisplay(l.ctx, nil, &servertype.UserUpdateDisplayReq{
			UserId: createRes.UserID,
			Avatar: in.Avatar,
		})
	}

	partner := digitalmodels.OpenDigital{
		DigitalID:  createRes.UserID,
		OwnerID:    in.OwnerId,
		Runtime:    in.Runtime,
		Visibility: visibility,
		Source:     in.Source,
		Status:     digitalmodels.DigitalStatusEnabled,
	}
	res := &open_rpc.CreateDigitalRes{DigitalId: partner.DigitalID}
	if in.Runtime == digitalmodels.DigitalRuntimeExternal {
		appKey, appSecret := newExternalCredentials()
		partner.AppKey = appKey
		partner.AppSecret = appSecret
		res.AppKey = appKey
		res.AppSecret = appSecret
	}
	if err := l.svcCtx.DB.Create(&partner).Error; err != nil {
		return nil, errors.New("创建数字伙伴失败")
	}
	if in.Runtime == digitalmodels.DigitalRuntimeBuiltin {
		builtin, err := builtinConfigFrom(in.SystemPrompt, in.LlmModelId, in.Tools, in.McpServerIds)
		if err != nil {
			return nil, err
		}
		cfg := digitalmodels.OpenDigitalConfig{DigitalID: partner.DigitalID, AppID: in.AppId, BuiltinConfig: builtin}
		if err := l.svcCtx.DB.Create(&cfg).Error; err != nil {
			l.logger.Error(model.LogMsg{Text: "保存数字伙伴配置失败", Data: map[string]any{"err": err.Error(), "digitalId": partner.DigitalID}})
			return nil, errors.New("保存数字伙伴配置失败")
		}
	}
	return res, nil
}

func newExternalCredentials() (appKey, appSecret string) {
	appKey = fmt.Sprintf("dig_%s", uuid.New().String()[:8])
	appSecret = uuid.New().String() + uuid.New().String()
	return appKey, appSecret
}

func builtinConfigFrom(prompt, modelID, tools, mcp string) (*digitalmodels.BuiltinConfig, error) {
	cfg := &digitalmodels.BuiltinConfig{SystemPrompt: prompt, LLMModelID: modelID}
	if tools != "" {
		if err := json.Unmarshal([]byte(tools), &cfg.Tools); err != nil {
			return nil, errors.New("tools 不是 JSON 数组")
		}
	}
	if mcp != "" {
		if err := json.Unmarshal([]byte(mcp), &cfg.McpServerIDs); err != nil {
			return nil, errors.New("mcp 不是 JSON 数组")
		}
	}
	return cfg, nil
}
