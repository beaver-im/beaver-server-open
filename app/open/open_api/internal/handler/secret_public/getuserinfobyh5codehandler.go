package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/secret_public"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUserInfoByH5CodeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUserInfoByH5CodeReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := secret_public.NewGetUserInfoByH5CodeLogic(r.Context(), svcCtx)
		resp, err := l.GetUserInfoByH5Code(&req)
		response.Response(r, w, resp, err)
	}
}
