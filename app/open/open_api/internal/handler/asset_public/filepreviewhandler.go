package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/asset_public"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func FilePreviewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FilePreviewReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := asset_public.NewFilePreviewLogic(r.Context(), svcCtx)
		if _, err := l.FilePreview(&req, w, r); err != nil {
			response.Response(r, w, nil, err)
		}
	}
}
