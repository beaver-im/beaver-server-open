// Package remotetype 出站 S2S 的公共类型（跨对端换票共用协议）。
package remotetype

// auth_public / go-zero 换票（JSON lowerCamel + 信封 result）。
type (
	TokenRequest struct {
		ClientID     string `json:"clientId"`
		ClientSecret string `json:"clientSecret"`
	}

	TokenResponse struct {
		AccessToken string `json:"accessToken"`
		TokenType   string `json:"tokenType"`
		ExpiresIn   int    `json:"expiresIn"`
	}
)

// OAuthFormTokenResponse 外仓 machine/v1/token 裸 JSON（snake_case，不经 go-zero 信封）。
type OAuthFormTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}