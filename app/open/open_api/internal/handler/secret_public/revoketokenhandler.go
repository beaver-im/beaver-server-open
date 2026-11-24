package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/secret_public"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func RevokeTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RevokeTokenReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := secret_public.NewRevokeTokenLogic(r.Context(), svcCtx)
		resp, err := l.RevokeToken(&req, r.Header.Get("Oauth-Id"), r.Header.Get("Oauth-Secret"))
		response.Response(r, w, resp, err)
	}
}
