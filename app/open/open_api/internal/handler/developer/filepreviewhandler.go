package handler

import (
	"net/http"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
)

func FilePreviewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fileKey := r.URL.Query().Get("fileKey")
		if fileKey == "" {
			http.Error(w, "缺少 fileKey 参数", http.StatusBadRequest)
			return
		}
		proxyPreview(w, r, fileKey)
	}
}
