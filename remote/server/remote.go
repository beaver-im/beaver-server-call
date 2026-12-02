package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/beaver-im/beaver-server-call/commonconfig"
	"github.com/beaver-im/beaver-server-call/utils/ajax"
)

const (
	tokenTTL  = 30 * time.Minute
	tokenSkew = 30 * time.Second
)

// Post 向指定对端发 POST（path 为完整业务路径）。
func Post[Res, Req any](ctx context.Context, peer, path string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("%s：Beaver 端点未初始化（remote/server.Init 未调用）", peer)
	}
	base, err := peerBase(peer)
	if err != nil {
		return nil, err
	}
	h, err := client.authHeader(ctx, peer, header)
	if err != nil {
		return nil, fmt.Errorf("%s：换取出站令牌失败: %w", peer, err)
	}
	return ajax.Post[Res](ctx, base+path, "", h, body)
}

// Get 向指定对端发 GET。
func Get[Res any](ctx context.Context, peer, path string, header http.Header, q url.Values) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("%s：Beaver 端点未初始化（remote/server.Init 未调用）", peer)
	}
	base, err := peerBase(peer)
	if err != nil {
		return nil, err
	}
	h, err := client.authHeader(ctx, peer, header)
	if err != nil {
		return nil, fmt.Errorf("%s：换取出站令牌失败: %w", peer, err)
	}
	endpoint := base + path
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	return ajax.Get[Res](ctx, endpoint, "", h)
}

// Delete 向指定对端发 DELETE。
func Delete[Res, Req any](ctx context.Context, peer, path string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("%s：Beaver 端点未初始化（remote/server.Init 未调用）", peer)
	}
	base, err := peerBase(peer)
	if err != nil {
		return nil, err
	}
	h, err := client.authHeader(ctx, peer, header)
	if err != nil {
		return nil, fmt.Errorf("%s：换取出站令牌失败: %w", peer, err)
	}
	return ajax.Delete[Res](ctx, base+path, "", h, body)
}

func (c *Client) authHeader(ctx context.Context, peer string, header http.Header) (http.Header, error) {
	bearer, err := c.bearerToken(ctx, peer)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	for k, vs := range header {
		for _, v := range vs {
			h.Set(k, v)
		}
	}
	h.Set("Authorization", bearer)
	return h, nil
}

func (c *Client) bearerToken(ctx context.Context, peer string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if tok, ok := c.tokens[peer]; ok && tok.bearer != "" && time.Now().Before(tok.expiresAt.Add(-tokenSkew)) {
		return tok.bearer, nil
	}
	base, secret, err := peerCred(peer)
	if err != nil {
		return "", err
	}
	token, expiresIn, err := GetToken(ctx, base, peer, c.clientID, secret)
	if err != nil {
		return "", err
	}
	ttl := tokenTTL
	if expiresIn > 0 {
		ttl = time.Duration(expiresIn) * time.Second
	}
	bearer := "Bearer " + token
	c.tokens[peer] = &cachedToken{bearer: bearer, expiresAt: time.Now().Add(ttl)}
	return bearer, nil
}

func peerBase(peer string) (string, error) {
	base, _, err := peerCred(peer)
	return base, err
}

func peerCred(peer string) (baseURL, secret string, err error) {
	switch peer {
	case "account":
		baseURL, secret = commonconfig.BeaverAccountUrl, commonconfig.BeaverAccountSecret
	case "relation":
		baseURL, secret = commonconfig.BeaverRelationUrl, commonconfig.BeaverRelationSecret
	case "message":
		baseURL, secret = commonconfig.BeaverMessageUrl, commonconfig.BeaverMessageSecret
	case "asset":
		baseURL, secret = commonconfig.BeaverAssetUrl, commonconfig.BeaverAssetSecret
	case "notification":
		baseURL, secret = commonconfig.BeaverNotificationUrl, commonconfig.BeaverNotificationSecret
	case "platform":
		baseURL, secret = commonconfig.BeaverPlatformUrl, commonconfig.BeaverPlatformSecret
	default:
		return "", "", fmt.Errorf("未知对端 %s", peer)
	}
	if baseURL == "" || secret == "" {
		return "", "", fmt.Errorf("RemoteProxy.%s 缺少 BaseURL 或 ClientSecret", peer)
	}
	return baseURL, secret, nil
}
