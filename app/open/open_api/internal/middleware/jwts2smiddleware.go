package middleware

import (
	"net/http"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/config"
	openjwt "github.com/beaver-im/beaver-server-open/middleware/jwt"
	"github.com/beaver-im/beaver-server-open/utils/s2s"
	"github.com/zeromicro/go-zero/rest"
)

// JwtS2sMiddleware 由 .api 的 `@server middleware: JwtS2s` 声明接线。
// open 域唯一验票闸门：服务票与数字伙伴票都是同一种 JWT、同一受众，
// 差异只在 styp/sub，由下游从 context 取。这里只装配，不含验签逻辑。
type JwtS2sMiddleware struct {
	mw rest.Middleware
}

func NewJwtS2sMiddleware(c config.Config) *JwtS2sMiddleware {
	return &JwtS2sMiddleware{mw: openjwt.NewJwtS2s(c.S2S.Secret, s2s.AudienceOpen, openjwt.MustVerifier(c.Assertion))}
}

func (m *JwtS2sMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.mw(next)
}
