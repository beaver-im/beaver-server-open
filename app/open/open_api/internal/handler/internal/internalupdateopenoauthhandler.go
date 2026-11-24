package handler

import (
	"beaver/common/response"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/internal"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func InternalUpdateOpenOAuthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.InternalUpdateOpenOAuthReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewInternalUpdateOpenOAuthLogic(r.Context(), svcCtx)
		resp, err := l.InternalUpdateOpenOAuth(&req)
		response.Response(r, w, resp, err)
	}
}
