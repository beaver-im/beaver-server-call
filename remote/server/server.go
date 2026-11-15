/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// Package server 收费模块调 A 主体（beaver-server）核心能力的 S2S 出站客户端。
//
// 口径与 beaver-server 侧 remote/<模块> 一致：client_credentials 到对端 /internal/token 换
// Bearer，再带票 POST /internal/<Module>.<Method>；响应是 go-zero 信封 {code,msg,result}，
// result 解成 proto 类型 JSON。token 缓存到过期前 30 秒，锁住换票，失败不重试。
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config A 主体端点注册表项（BaseURL 指向 datasync_api，凭据与对端 S2S.Clients 成对）。
type Config struct {
	BaseURL      string `json:",optional"`
	ClientID     string `json:",optional"`
	ClientSecret string `json:",optional"`
}

const (
	// tokenTTL 对端没给 expires_in 时的兜底有效期。
	tokenTTL = 30 * time.Minute
	// tokenSkew 提前量：快过期就重换，避免请求发出时刚好失效。
	tokenSkew = 30 * time.Second
	// requestTimeout 单次出站请求超时。
	requestTimeout = 10 * time.Second
)

// Client A 主体 S2S 出站客户端（token 缓存 + 带票发包）。
type Client struct {
	cfg Config

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}

// New 构造客户端；BaseURL 为空时返回 nil（本面未启用对 A 主体的出站依赖，调用即报错）。
func New(cfg Config) *Client {
	if cfg.BaseURL == "" {
		return nil
	}
	return &Client{cfg: cfg}
}

// envelope go-zero 统一响应信封。
type envelope struct {
	Code   int             `json:"code"`
	Msg    string          `json:"msg"`
	Result json.RawMessage `json:"result"`
}

// call 换票（必要时）+ POST JSON，把信封 result 解进 out（out 必须为指针）。
func (c *Client) call(ctx context.Context, path string, req any, out any) error {
	bearer, err := c.bearerToken(ctx)
	if err != nil {
		return fmt.Errorf("%s：换取出站令牌失败: %w", path, err)
	}
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("%s：请求序列化失败: %w", path, err)
	}
	ctx2, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx2, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%s：构造请求失败: %w", path, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", bearer)

	httpResp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("%s：请求失败: %w", path, err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("%s：读取响应失败: %w", path, err)
	}
	if httpResp.StatusCode == http.StatusUnauthorized {
		// 票据失效：清缓存，让下次调用重新换票。
		c.mu.Lock()
		c.bearer = ""
		c.mu.Unlock()
		return fmt.Errorf("%s：对端返回 401（令牌无效或过期）: %s", path, truncate(raw))
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("%s：响应不是合法信封: %w（body=%s）", path, err, truncate(raw))
	}
	if env.Code != 0 {
		return fmt.Errorf("%s：对端业务失败 code=%d msg=%s", path, env.Code, env.Msg)
	}
	if len(env.Result) == 0 || string(env.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Result, out); err != nil {
		return fmt.Errorf("%s：result 解码失败: %w", path, err)
	}
	return nil
}

// bearerToken 取本次请求要带的 Authorization 值，必要时先去换票。
func (c *Client) bearerToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	tok, exp, err := c.exchange(ctx)
	if err != nil {
		return "", err
	}
	c.bearer = "Bearer " + tok
	c.expiresAt = time.Now().Add(exp)
	return c.bearer, nil
}

// exchange 换一次票：POST /internal/token 表单（client_credentials）。
func (c *Client) exchange(ctx context.Context) (string, time.Duration, error) {
	form := "grant_type=client_credentials&client_id=" + c.cfg.ClientID + "&client_secret=" + c.cfg.ClientSecret
	ctx2, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx2, http.MethodPost, c.cfg.BaseURL+"/internal/token",
		bytes.NewReader([]byte(form)))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("换票请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, fmt.Errorf("换票响应读取失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("换票失败 status=%d body=%s", resp.StatusCode, truncate(raw))
	}
	var out struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", 0, fmt.Errorf("换票响应解析失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("换票响应缺少 access_token")
	}
	exp := tokenTTL
	if out.ExpiresIn > 0 {
		exp = time.Duration(out.ExpiresIn) * time.Second
	}
	return out.AccessToken, exp, nil
}

func truncate(b []byte) string {
	if len(b) > 200 {
		return string(b[:200]) + "..."
	}
	return string(b)
}
