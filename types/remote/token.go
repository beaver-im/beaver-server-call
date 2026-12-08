// Package remotetype 出站 S2S 的公共类型（跨对端 auth_public/v1/issue 共用协议）。
package remotetype

// auth_public / go-zero 换票（JSON lowerCamel + 信封 result）。
type (
	// TokenRequest 换票端点的请求体（client_credentials）。
	TokenRequest struct {
		ClientID     string `json:"clientId"`
		ClientSecret string `json:"clientSecret"`
	}

	// TokenResponse 换票端点的回包（标准 .api 信封 result；ajax.Post 已解信封）。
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