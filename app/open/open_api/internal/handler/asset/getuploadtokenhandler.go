package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/asset"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUploadTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUploadTokenReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := asset.NewGetUploadTokenLogic(r.Context(), svcCtx)
		resp, err := l.GetUploadToken(&req)
		response.Response(r, w, resp, err)
	}
}
