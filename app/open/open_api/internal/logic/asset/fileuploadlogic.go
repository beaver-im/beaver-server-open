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

package asset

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

type FileUploadLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// Portal 文件上传（透传主站 asset）
func NewFileUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadLogic {
	return &FileUploadLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("FileUpload", ctx),
	}
}

// FileUpload 把浏览器 multipart 原样转发给主站 /beaver/api/asset/file/v1/upload。
//
// 字节流不落内存也不解析：Content-Type（含 boundary）连体一起透传，主站响应也原样回写。
// 出站身份由 remote/server 按 RemoteProxy.Beaver 换机器票提供，前端票到此为止；
// 因此这里不返回 JSON 包装体，成功时 resp 恒为 nil，由 handler 直接结束请求。
func (l *FileUploadLogic) FileUpload(req *types.FileUploadReq, w http.ResponseWriter, r *http.Request) (resp *types.FileUploadRes, err error) {
	res, err := server.UploadAssetFileApi(l.ctx, &servertype.UploadAssetFileReq{
		ContentType: r.Header.Get("Content-Type"),
		Body:        r.Body,
	})
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	relayUpstreamResponse(w, res.StatusCode, res.ContentType, res.ContentDisposition, res.CacheControl, res.ContentLength, res.Body)
	return nil, nil
}

// relayUpstreamResponse 回写上游响应的状态码、透传头与字节流。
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
