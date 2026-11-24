package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/asset"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func FileUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FileUploadReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := asset.NewFileUploadLogic(r.Context(), svcCtx)
		if _, err := l.FileUpload(&req, w, r); err != nil {
			response.Response(r, w, nil, err)
		}
	}
}
