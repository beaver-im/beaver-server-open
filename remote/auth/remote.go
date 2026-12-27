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

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-open/types/remote"
	"github.com/beaver-im/beaver-server-open/utils/ajax"
)

const (
	tokenTTL  = 30 * time.Minute
	tokenSkew = 30 * time.Second
)

// Post 发一次 POST 的 JSON 请求，返回值是信封 result 解成的 Res。
func Post[Res, Req any](ctx context.Context, path string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("auth：端点未初始化（remote/auth.Init 未调用）")
	}
	base, secret, err := cred()
	if err != nil {
		return nil, err
	}
	h, err := client.authHeader(ctx, base, secret, header)
	if err != nil {
		return nil, fmt.Errorf("auth：换取出站令牌失败: %w", err)
	}
	return ajax.Post[Res](ctx, base+path, "", h, body)
}

func (c *Client) authHeader(ctx context.Context, base, secret string, header http.Header) (http.Header, error) {
	bearer, err := c.bearerToken(ctx, base, secret)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	for k, vs := range header {
		for _, v := range vs {
			h.Set(k, v)
		}
	}
	h.Set("Authorization", bearer)
	return h, nil
}

func (c *Client) bearerToken(ctx context.Context, base, secret string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	token, expiresIn, err := GetToken(ctx, base, c.clientID, secret)
	if err != nil {
		return "", err
	}
	ttl := tokenTTL
	if expiresIn > 0 {
		ttl = time.Duration(expiresIn) * time.Second
	}
	c.bearer = "Bearer " + token
	c.expiresAt = time.Now().Add(ttl)
	return c.bearer, nil
}

func cred() (baseURL, secret string, err error) {
	baseURL, secret = commonconfig.BeaverAuthUrl, commonconfig.BeaverAuthSecret
	if baseURL == "" || secret == "" {
		return "", "", fmt.Errorf("RemoteProxy.auth 缺少 BaseURL 或 ClientSecret")
	}
	return baseURL, secret, nil
}

// GetToken 向鉴权中心换票：POST /beaver/api/auth/auth_public/v1/issue。
func GetToken(ctx context.Context, baseURL, clientID, clientSecret string) (string, int, error) {
	out, err := ajax.Post[remotetype.TokenResponse](ctx, baseURL, "/beaver/api/auth/auth_public/v1/issue", nil, remotetype.TokenRequest{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})
	if err != nil {
		return "", 0, fmt.Errorf("秘钥签发失败(auth): %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("秘钥签发响应缺少 accessToken")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
