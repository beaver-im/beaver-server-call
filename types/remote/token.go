// Package remotetype 出站 S2S 的公共响应类型（与具体对端无关的部分）。
package remotetype

// TokenResponse OAuth2 client_credentials 换票响应体（go-zero 响应信封的 result；ajax.Post 已解信封）。
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}
