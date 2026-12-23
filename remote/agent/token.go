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

package agent

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-open/types/remote"
	"github.com/beaver-im/beaver-server-open/utils/ajax"
)

// GetToken 用 client_credentials 换一次出站令牌，返回 access_token 与有效期（秒，0 表示对端没给）。
//
// 换票是 beaver-ai 的一个独立接口，地址和表单都在这里，调用方只管拿票。
func GetTokenApi(ctx context.Context, clientID, clientSecret string) (string, int, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)

	out, err := ajax.PostForm[remotetype.OAuthFormTokenResponse](ctx, commonconfig.AgentUrl+"/beaver-ai/api/agent/machine/v1/token", nil, form)
	if err != nil {
		return "", 0, fmt.Errorf("换票失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("换票响应缺少 access_token")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
