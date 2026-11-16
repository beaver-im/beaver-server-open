package handler

import (
	"net/http"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
)

func FileUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// multipart 文件流直接透传到主站 asset：不解析 body，boundary 随 Content-Type 原样转发。
		// 入站由路由组 JwtS2s 验机器票；出站换成本服务自签的 core:api 机器票，透传前端票已不成立。
		proxyUpload(w, r, svcCtx)
	}
}
