// Package server 本仓 → beaver-server 各域（RemoteProxy 按服务扁平登记）的 S2S 出站客户端。
//
// 每个对端各自一把 ClientSecret，换票打该对端 /auth_public/v1/issue；票受众仍为 core:api。
package server

import (
	"sync"
	"time"
)

var client *Client

// Init 装配出站身份（client_id = 本服务 Name 短名）。各对端密钥/地址由 commonconfig.Load 灌入。
func Init(clientID string) {
	client = &Client{clientID: clientID, tokens: map[string]*cachedToken{}}
}

type cachedToken struct {
	bearer    string
	expiresAt time.Time
}

// Client 按对端缓存机器票。
type Client struct {
	clientID string

	mu     sync.Mutex
	tokens map[string]*cachedToken
}
