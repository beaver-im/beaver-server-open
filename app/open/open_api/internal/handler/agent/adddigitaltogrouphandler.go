package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/agent"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func AddDigitalToGroupHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AddDigitalToGroupReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := agent.NewAddDigitalToGroupLogic(r.Context(), svcCtx)
		resp, err := l.AddDigitalToGroup(&req)
		response.Response(r, w, resp, err)
	}
}
