package handler

import (
	"github.com/beaver-im/beaver-server-open/pkg/common/response"
	logic "github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/developer"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UserSearchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserSearchReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewUserSearchLogic(r.Context(), svcCtx)
		resp, err := l.UserSearch(&req)
		response.Response(r, w, resp, err)
	}
}
