// Package s2s OAuth2 access token（HS256 JWT）的纯逻辑：签发 / 验签 / 调用方凭据校验 / Principal context。
// 不依赖 http.Handler；HTTP 中间件接线在 middleware/jwt/jwtS2s.go。
//
// 票据是 open 域唯一凭据：外部数字伙伴（龙虾等）、内部团队服务换票后都拿同一种 JWT，
// 下游一律验签后从 claims 取身份，不再二次查 token 表。字段对齐 RFC 6749 + RFC 7519：
//   - iss 签发方（服务名）  sub 资源主体 ID  aud 受众（open:api）
//   - scope 授权域（空格分隔）  jti 票据唯一 ID  exp/iat 有效期
//   - cid 调用方 client_id  styp 主体类型（digital / service）
package s2s

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v4"
)

const (
	// AudienceOpen open 域唯一票据受众；签发与验签必须一致。
	AudienceOpen = "open:api"
	// TokenTTL access token 有效期。
	TokenTTL = 2 * time.Hour

	// HeaderClientID 验签通过后重建的、不可伪造的调用方标识头。
	HeaderClientID = "X-Client-Id"

	// SubjectTypeDigital 主体：外接数字伙伴（含龙虾等外部 agent）。
	SubjectTypeDigital = "digital"
	// SubjectTypeService 主体：团队内部服务账号。
	SubjectTypeService = "service"
)

// Claims 是 access token 的载荷。
type Claims struct {
	ClientID    string `json:"cid"`             // 调用方 client_id
	SubjectType string `json:"styp"`            // 主体类型：digital / service
	Scope       string `json:"scope,omitempty"` // 空格分隔的授权域
	jwtlib.StandardClaims
}

// IssueArgs 签发票据入参，用具名结构避免长参数列表错位。
type IssueArgs struct {
	Secret      string
	Issuer      string
	ClientID    string
	SubjectType string
	SubjectID   string
	Audience    string
	Scopes      []string
	TTL         time.Duration
}

// IssueToken 签发 HS256 JWT access token。
func IssueToken(a IssueArgs) (string, error) {
	if a.Secret == "" {
		return "", errors.New("签发密钥未配置")
	}
	if a.SubjectID == "" {
		return "", errors.New("缺少资源主体")
	}
	if a.TTL <= 0 {
		a.TTL = TokenTTL
	}
	now := time.Now()
	claims := Claims{
		ClientID:    a.ClientID,
		SubjectType: a.SubjectType,
		Scope:       strings.Join(a.Scopes, " "),
		StandardClaims: jwtlib.StandardClaims{
			Issuer:    a.Issuer,
			Subject:   a.SubjectID,
			Audience:  a.Audience,
			ExpiresAt: now.Add(a.TTL).Unix(),
			IssuedAt:  now.Unix(),
			Id:        randomHex(16),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(a.Secret))
}

// Verified 验签后的票据内容，全部来自签名保护 claims，不可被请求头伪造。
type Verified struct {
	ClientID    string
	SubjectType string
	SubjectID   string
	Scopes      []string
	Issuer      string
}

// VerifyToken 验 HS256 JWT：签名 + 受众 + 过期，返回票据中的身份与授权信息。
func VerifyToken(secret, aud, raw string) (*Verified, error) {
	if secret == "" {
		return nil, errors.New("验签密钥未配置")
	}
	parsed, err := jwtlib.ParseWithClaims(raw, &Claims{}, func(t *jwtlib.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("非预期签名算法: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	c, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("无效的令牌")
	}
	if !c.VerifyAudience(aud, true) {
		return nil, errors.New("令牌受众不匹配")
	}
	if c.Subject == "" {
		return nil, errors.New("令牌缺少资源主体")
	}
	return &Verified{
		ClientID:    c.ClientID,
		SubjectType: c.SubjectType,
		SubjectID:   c.Subject,
		Scopes:      strings.Fields(c.Scope),
		Issuer:      c.Issuer,
	}, nil
}

type ctxKey struct{}
type verifiedCtxKey struct{}

// WithPrincipal 把已验签的调用方 clientID 注入 context。
func WithPrincipal(ctx context.Context, clientID string) context.Context {
	return context.WithValue(ctx, ctxKey{}, clientID)
}

// PrincipalFromContext 取已验签的调用方 clientID（无则空串）。
func PrincipalFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}

// WithVerified 把整张验签后的票据注入 context，下游按主体类型 / 资源 ID 做归属校验。
func WithVerified(ctx context.Context, v *Verified) context.Context {
	return context.WithValue(ctx, verifiedCtxKey{}, v)
}

// VerifiedFromContext 取验签后的票据；未经验票中间件则为 nil（fail-closed）。
func VerifiedFromContext(ctx context.Context) *Verified {
	if v, ok := ctx.Value(verifiedCtxKey{}).(*Verified); ok {
		return v
	}
	return nil
}

// ClientEntry 入站注册表里的一个服务调用方条目。
type ClientEntry struct {
	ClientID     string
	ClientSecret string
	Scopes       []string
	Enabled      bool
}

// AuthenticateClient 校验 client_credentials：按 ClientID 找到条目、Enabled 为真、
// client_secret 常量时间比对一致。fail-closed：空值一律拒绝。
func AuthenticateClient(clients map[string]ClientEntry, clientID, clientSecret string) ([]string, bool) {
	if clientID == "" || clientSecret == "" {
		return nil, false
	}
	for _, c := range clients {
		if c.ClientID != clientID || !c.Enabled || c.ClientSecret == "" {
			continue
		}
		return c.Scopes, subtle.ConstantTimeCompare([]byte(clientSecret), []byte(c.ClientSecret)) == 1
	}
	return nil, false
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
