/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package handler

import (
	"net/http"

	"github.com/beaver-im/beaver-server-open/pkg/common/response"
	logic "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/developer"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ImportDigitalKnowledgeSourceDocHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ImportDigitalKnowledgeSourceDocReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		l := logic.NewImportDigitalKnowledgeSourceDocLogic(r.Context(), svcCtx)
		resp, err := l.ImportDigitalKnowledgeSourceDoc(&req)
		response.Response(r, w, resp, err)
	}
}
