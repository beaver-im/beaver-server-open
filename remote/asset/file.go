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
 *
 * beaver-server-header-v1
 */

// asset 文件类出站：预览是字节流透传，不能被 ajax 解成信封。
package asset

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	assettype "github.com/beaver-im/beaver-server-open/types/remote/asset"
	"github.com/beaver-im/beaver-server-open/utils/ajax"
)

const previewAssetFileTimeout = 30 * time.Second

// PreviewAssetFileApi 按 fileKey 取主站文件预览。
func PreviewAssetFileApi(ctx context.Context, in *assettype.PreviewAssetFileReq) (*assettype.PreviewAssetFileRes, error) {
	base, err := BaseURL()
	if err != nil {
		return nil, err
	}
	endpoint := base + "/beaver/api/asset/file_public/v1/preview?fileKey=" + url.QueryEscape(in.FileKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("预览请求构造失败: %w", err)
	}

	resp, err := doFileTransfer(req, previewAssetFileTimeout)
	if err != nil {
		return nil, err
	}
	return &assettype.PreviewAssetFileRes{
		StatusCode:         resp.StatusCode,
		ContentType:        resp.Header.Get("Content-Type"),
		ContentLength:      resp.ContentLength,
		ContentDisposition: resp.Header.Get("Content-Disposition"),
		CacheControl:       resp.Header.Get("Cache-Control"),
		Body:               resp.Body,
	}, nil
}

func doFileTransfer(req *http.Request, timeout time.Duration) (*http.Response, error) {
	if client == nil {
		return nil, fmt.Errorf("asset：端点未初始化（remote/asset.Init 未调用）")
	}
	base, secret, err := cred()
	if err != nil {
		return nil, err
	}
	h, err := client.authHeader(req.Context(), base, secret, nil)
	if err != nil {
		return nil, fmt.Errorf("asset：换取出站令牌失败: %w", err)
	}
	for k, vs := range h {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	resp, err := ajax.HTTPClient(timeout).Do(req)
	if err != nil {
		return nil, fmt.Errorf("主站文件服务不可用: %w", err)
	}
	return resp, nil
}
