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

// Package server 本仓 → Beaver（RemoteProxy.Beaver：A 主体 beaver-server 整体，唯一入口 gateway_api）的 S2S 出站客户端。
//
// 团队之间不互通：本仓不直连 Beaver 内部的 etcd、不 import 它的 pb，统一走
// RemoteProxy.Beaver 登记的 gateway_api 六段 /beaver/api/{service}/machine/v1/{action} 契约（client_credentials 换票 + Bearer），不经过任何编排门面。
//
// 结构对齐 beaver-server/remote/<模块>：
//   - enter.go         装配凭据（Init），持有本包唯一的 Client（token 缓存挂在这里）
//   - remote.go        秘钥签发与发包的 plumbing（Post / Get / Delete）
//   - token.go         auth 秘钥签发（POST /beaver/api/account/auth_public/v1/issue，经网关转 account）
//   - capabilities.go  按 Beaver 业务模块分组的业务函数
//
// 业务侧直接调包级函数（server.UserListInfo(ctx, nil, req)），不持有 Client、不经 svc 转发。
// 契约在 types/remote/server：本仓按实际消费的字段自持，不引用 Beaver 内部类型。
package server

import (
	"sync"
	"time"
)

// client 本包唯一的出站客户端，Init 时装配。
var client *Client

// Init 装配出站凭据（RemoteProxy.Beaver 里本团队的一套 client_credentials）。
// 只在该服务装配依赖时调用一次；对端域名由 commonconfig.Load 从 RemoteProxy.Beaver 灌进 BeaverUrl。
func Init(clientID, clientSecret string) {
	client = &Client{clientID: clientID, clientSecret: clientSecret}
}

// Client 持凭据与换来的票，换票缓存挂在它上面。
//
// 业务方法一律是包级函数（对齐 beaver-server/remote 范式），本类型只负责「用谁的票」，
// 不对外暴露任何 Method —— svc 里不该出现它。
type Client struct {
	clientID     string
	clientSecret string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}
