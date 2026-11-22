package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"
)

// Portal 的文件能力由本服务透传到主站 asset，浏览器只看到 /beaver-open/...：
//   - 上传：把前端 multipart 流交给 remote/server 的 UploadAssetFileApi，出站票由该通道换；
//   - 预览：把 fileKey 交给 PreviewAssetFileApi，跟随主站 302 后回传文件字节流。
//
// 这里只做「HTTP 入参 → 出站接口 → HTTP 响应回写」，不拼对端 URL、不取票、不解信封。
// 字节流接口没有可编排的业务逻辑（既不解析 Req 也不组装 Res），故不经 logic 层，
// 由 handler 直接调 remote/server 的 XxxApi。

// proxyUpload 透传 multipart 上传请求。
func proxyUpload(w http.ResponseWriter, r *http.Request) {
	res, err := server.UploadAssetFileApi(r.Context(), &servertype.UploadAssetFileReq{
		// multipart 的 boundary 在 Content-Type 里，必须原样透传。
		ContentType: r.Header.Get("Content-Type"),
		Body:        r.Body,
	})
	if err != nil {
		http.Error(w, `{"code":502,"msg":"上传服务不可用"}`, http.StatusBadGateway)
		return
	}
	defer res.Body.Close()

	writeFileProxy(w, res.StatusCode, res.ContentType, res.ContentLength, res.ContentDisposition, res.CacheControl, res.Body)
}

// proxyPreview 透传文件预览（浏览器地址栏始终是 beaver-open 域名）。
func proxyPreview(w http.ResponseWriter, r *http.Request, fileKey string) {
	res, err := server.PreviewAssetFileApi(r.Context(), &servertype.PreviewAssetFileReq{FileKey: fileKey})
	if err != nil {
		http.Error(w, "预览服务不可用", http.StatusBadGateway)
		return
	}
	defer res.Body.Close()

	writeFileProxy(w, res.StatusCode, res.ContentType, res.ContentLength, res.ContentDisposition, res.CacheControl, res.Body)
}

// writeFileProxy 把主站响应状态、透传头与 body 原样回写。
// 不套本服务的 {code,msg,result} 信封：上传要透传 asset 信封，预览要透传图片二进制。
func writeFileProxy(w http.ResponseWriter, status int, contentType string, contentLength int64, disposition, cacheControl string, body io.Reader) {
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if contentLength > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
	}
	if disposition != "" {
		w.Header().Set("Content-Disposition", disposition)
	}
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	w.WriteHeader(status)
	_, _ = io.Copy(w, body)
}
