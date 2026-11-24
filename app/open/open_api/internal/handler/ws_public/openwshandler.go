package handler

import (
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/logic/ws_public"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	"github.com/beaver-im/beaver-server-open/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// OpenWsHandler 长连接端点：升级后连接由 logic 直接接管，不再回写 JSON。
// 与 goctl 默认模板的差异是 OpenWs 需要原始 ResponseWriter/Request 才能升级协议。
func OpenWsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OpenWsReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := ws_public.NewOpenWsLogic(r.Context(), svcCtx)
		if _, err := l.OpenWs(&req, w, r); err != nil {
			response.Response(r, w, nil, err)
		}
	}
}
