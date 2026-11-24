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

// A 主体（beaver-server）文件类出站接口的出入参类型（asset 域）。
//
// 这两个接口是字节流透传，不是 {code,msg,result} 信封：上传原样透传 asset 的信封体，
// 预览原样透传文件字节（主站可能 302 到私有签 URL），所以 Res 用状态码 + 透传头 + Body 描述。
package server

import "io"

// 上传主站通用文件：POST /beaver/api/asset/file/v1/upload
type (
	UploadAssetFileReq struct {
		ContentType string    // 前端 multipart 的 Content-Type（含 boundary），必须原样透传
		Body        io.Reader // multipart 请求体，流式转发，不落内存
	}
	UploadAssetFileRes struct {
		StatusCode         int
		ContentType        string
		ContentLength      int64
		ContentDisposition string
		CacheControl       string
		Body               io.ReadCloser // 调用方负责 Close
	}
)

// 取主站文件预览：GET /beaver/api/asset/file_public/v1/preview?fileKey=
type (
	PreviewAssetFileReq struct {
		FileKey string
	}
	PreviewAssetFileRes struct {
		StatusCode         int
		ContentType        string
		ContentLength      int64
		ContentDisposition string
		CacheControl       string
		Body               io.ReadCloser // 调用方负责 Close
	}
)
