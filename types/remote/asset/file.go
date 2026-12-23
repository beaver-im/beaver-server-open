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

// A 主体（beaver-server）文件类出站接口的出入参类型（asset 域）。
//
// 预览是字节流透传，不是 {code,msg,result} 信封：主站可能 302 到私有签 URL，
// Res 用状态码 + 透传头 + Body 描述。
package asset

import "io"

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

// 代领 asset 短时上传能力票：POST /beaver/api/asset/file/v1/upload_token（S2S 保护）。
type (
	GetUploadTokenReq struct {
		UserID string `json:"userId"`
	}
	GetUploadTokenRes struct {
		UploadToken string `json:"uploadToken"`
		ExpiresIn   int64  `json:"expiresIn"`
	}
)
