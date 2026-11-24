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

package asset_public

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"

	beaverlog "github.com/beaver-im/beaver-server-open/utils/beaverlog"
)

type FilePreviewLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// Portal 文件预览（透传主站 asset）
func NewFilePreviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePreviewLogic {
	return &FilePreviewLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("FilePreview", ctx),
	}
}

// FilePreview 按 fileKey 取主站预览并原样回写。
//
// 走 <img src> 的浏览器请求不带令牌头，所以本路由公开；域名全程停在 beaver-open。
// 主站可能 302 到私有签 URL，remote/server 的 client 会跟随，最终拿到文件字节。
func (l *FilePreviewLogic) FilePreview(req *types.FilePreviewReq, w http.ResponseWriter, r *http.Request) (resp *types.FilePreviewRes, err error) {
	res, err := server.PreviewAssetFileApi(l.ctx, &servertype.PreviewAssetFileReq{FileKey: req.FileKey})
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	relayUpstreamResponse(w, res.StatusCode, res.ContentType, res.ContentDisposition, res.CacheControl, res.ContentLength, res.Body)
	return nil, nil
}

// relayUpstreamResponse 回写上游响应的状态码、透传头与字节流。
// 与 logic/asset 的同名函数各自持有：两个包分属不同鉴权面，不为一处 10 行公共代码引入共享层。
func relayUpstreamResponse(w http.ResponseWriter, statusCode int, contentType, contentDisposition, cacheControl string, contentLength int64, body io.Reader) {
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if contentDisposition != "" {
		w.Header().Set("Content-Disposition", contentDisposition)
	}
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	if contentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}
	w.WriteHeader(statusCode)
	_, _ = io.Copy(w, body)
}
