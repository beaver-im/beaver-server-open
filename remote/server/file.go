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

// A 主体（beaver-server / asset 域）文件类出站接口。
//
// 预览是字节流透传，不能被 ajax 解成信封，所以只用本 peer 的带票工具（AuthHeader）取票，
// 再发原始 HTTP 请求把 Body 交给调用方。
package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/beaver-im/beaver-server-open/commonconfig"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
	"github.com/beaver-im/beaver-server-open/utils/ajax"
)

const previewAssetFileTimeout = 30 * time.Second

// PreviewAssetFileApi 按 fileKey 取主站文件预览。
//
// 默认 client 跟随主站的 302（七牛私有签 URL），最终拿到的是文件字节流。
func PreviewAssetFileApi(ctx context.Context, in *servertype.PreviewAssetFileReq) (*servertype.PreviewAssetFileRes, error) {
	endpoint := commonconfig.BeaverAssetUrl + "/beaver/api/asset/file_public/v1/preview?fileKey=" + url.QueryEscape(in.FileKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("预览请求构造失败: %w", err)
	}

	resp, err := doFileTransfer(req, previewAssetFileTimeout)
	if err != nil {
		return nil, err
	}
	return &servertype.PreviewAssetFileRes{
		StatusCode:         resp.StatusCode,
		ContentType:        resp.Header.Get("Content-Type"),
		ContentLength:      resp.ContentLength,
		ContentDisposition: resp.Header.Get("Content-Disposition"),
		CacheControl:       resp.Header.Get("Cache-Control"),
		Body:               resp.Body,
	}, nil
}

// doFileTransfer 补上出站机器票后发请求，返回未解析的原始响应（Body 由调用方 Close）。
func doFileTransfer(req *http.Request, timeout time.Duration) (*http.Response, error) {
	if client == nil {
		return nil, fmt.Errorf("asset：Beaver 端点未初始化（remote/server.Init 未调用）")
	}
	h, err := client.authHeader(req.Context(), "asset", nil)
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
