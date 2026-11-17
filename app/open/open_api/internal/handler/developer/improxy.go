package handler

import (
	"io"
	"net/http"
	"net/url"
	"time"

	s2s "github.com/beaver-im/beaver-server-open/utils/s2s"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/commonconfig"
	"github.com/beaver-im/beaver-server-open/utils/ajax"
)

// Portal 的文件能力由本服务透传到主站 asset，浏览器只看到 /beaver-open/...：
//   - 上传：复制前端 multipart 流 + 本服务自签的主站机器票，发到主站通用上传接口；
//   - 预览：按 fileKey 请求主站预览，跟随其 302（七牛私有签）后回传图片字节流。

// imUploadURL 主站文件通用上传（JwtS2s 机器票，按 yaml StorageType 路由）。
func imUploadURL() string {
	return commonconfig.BeaverUrl + "/beaver/api/asset/file/v1/upload"
}

// imPreviewURL 主站文件预览（公开路由，按 fileKey 返回本地文件或重定向到签 URL）。
func imPreviewURL(fileKey string) string {
	return commonconfig.BeaverUrl + "/beaver/api/asset/preview/v1/get?fileKey=" + url.QueryEscape(fileKey)
}

// proxyUpload 透传 multipart 上传请求。前端开发者票到此为止：主站只挂 JwtS2s，
// 认的是机器票而不是开发者票，所以这里用【目标 core 的密钥】自签一张 core:api 的票替换 Authorization。
// 拆密钥后本服务入站 S2S.Secret（open 团队）不能拿来签发给主站的票，必须用 Outbound.Secret（core 团队）。
// 不能把入站票原样往后传——网关发给本服务的是 open:internal 受众，主站会因受众不符拒掉。
func proxyUpload(w http.ResponseWriter, r *http.Request, svcCtx *svc.ServiceContext) {
	out := svcCtx.Config.S2S.Outbound
	if out.Secret == "" || out.Audience == "" {
		http.Error(w, `{"code":500,"msg":"未配置出站机器票"}`, http.StatusInternalServerError)
		return
	}
	token, err := s2s.Issue(out.Secret, out.Issuer, out.ClientID, out.Audience, nil, s2s.S2STTL)
	if err != nil {
		http.Error(w, `{"code":500,"msg":"签发机器票失败"}`, http.StatusInternalServerError)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, imUploadURL(), r.Body)
	if err != nil {
		http.Error(w, `{"code":500,"msg":"构造上传请求失败"}`, http.StatusInternalServerError)
		return
	}
	// multipart 的 boundary 在 Content-Type 里，必须原样带上。
	if ct := r.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := ajax.HTTPClient(120 * time.Second).Do(req)
	if err != nil {
		http.Error(w, `{"code":502,"msg":"上传服务不可用"}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyProxyResponse(w, resp)
}

// proxyPreview 透传文件预览。默认 client 跟随主站 302 到七牛私有签 URL，
// 最终把图片字节流原样写回，浏览器地址栏始终是 beaver-open 域名。
func proxyPreview(w http.ResponseWriter, r *http.Request, fileKey string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, imPreviewURL(fileKey), nil)
	if err != nil {
		http.Error(w, "构造预览请求失败", http.StatusInternalServerError)
		return
	}

	resp, err := ajax.HTTPClient(30 * time.Second).Do(req)
	if err != nil {
		http.Error(w, "预览服务不可用", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyProxyResponse(w, resp)
}

// copyProxyResponse 把下游响应状态、Content-Type、Content-Length 与 body 原样回写。
// 不套本服务的 {code,msg,result} 信封：上传要透传 asset 信封，预览要透传图片二进制。
func copyProxyResponse(w http.ResponseWriter, resp *http.Response) {
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Disposition", "Cache-Control"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
