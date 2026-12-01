/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// Package jwt 业务 HTTP 入站闸门：北向网关断言（ES256+JWKS）或东西向 S2S Token（HS256）。
package jwt

import (
	"net/http"
	"strings"

	"github.com/beaver-im/beaver-server-call/commonconfig"
	"github.com/beaver-im/beaver-server-call/utils/assertion"
	"github.com/beaver-im/beaver-server-call/utils/s2s"
	"github.com/zeromicro/go-zero/rest"
)

const (
	bearerPrefix  = "Bearer "
	headerUserID  = "Beaver-User-Id"
	headerAdminID = "Beaver-Admin-Id"
	headerLegacy  = "X-User-Id"
)

func NewJwtS2s(s2sSecret, audience string, verifier *assertion.Verifier) rest.Middleware {
	if verifier == nil {
		panic("网关断言 Verifier 未配置：业务面必须挂 Assertion JWKS")
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return inboundGate(s2sSecret, audience, verifier)(next)
	}
}

func MustVerifier(cfg commonconfig.AssertionVerify) *assertion.Verifier {
	v, err := assertion.NewVerifier(cfg.Issuer, cfg.JWKS, cfg.JWKSFile)
	if err != nil {
		panic("Assertion JWKS 非法: " + err.Error())
	}
	return v
}

func inboundGate(s2sSecret, aud string, verifier *assertion.Verifier) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get("Authorization"))
			if !strings.HasPrefix(raw, bearerPrefix) {
				http.Error(w, "缺少 Bearer 令牌", http.StatusUnauthorized)
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(raw, bearerPrefix))

			if claims, err := verifier.Verify(aud, token); err == nil {
				stripIdentityHeaders(r)
				if claims.AdminID != "" {
					r.Header.Set(headerAdminID, claims.AdminID)
				}
				if claims.UserID != "" {
					r.Header.Set(headerUserID, claims.UserID)
				}
				cid := claims.ClientID
				if cid == "" {
					cid = assertion.DefaultClientID
				}
				r.Header.Del(s2s.HeaderClientID)
				r.Header.Set(s2s.HeaderClientID, cid)
				next(w, r.WithContext(s2s.WithPrincipal(r.Context(), cid)))
				return
			}

			if s2sSecret == "" {
				http.Error(w, "S2S 密钥未配置，拒绝访问", http.StatusUnauthorized)
				return
			}
			clientID, err := s2s.Verify(s2sSecret, aud, token)
			if err != nil {
				http.Error(w, "调用方令牌校验失败: "+err.Error(), http.StatusUnauthorized)
				return
			}
			stripIdentityHeaders(r)
			r.Header.Del(s2s.HeaderClientID)
			r.Header.Set(s2s.HeaderClientID, clientID)
			next(w, r.WithContext(s2s.WithPrincipal(r.Context(), clientID)))
		}
	}
}

func stripIdentityHeaders(r *http.Request) {
	r.Header.Del(headerUserID)
	r.Header.Del(headerAdminID)
	r.Header.Del(headerLegacy)
}