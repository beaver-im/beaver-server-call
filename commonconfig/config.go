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

// Package commonconfig 出站 S2S 端点注册表（仓级共享，五个仓内容完全一致）。
//
// A 主体（beaver-server）对外是一个整体：唯一入口是 gateway_api，本仓只配一个
// Server.BaseURL + 一套 ClientID/ClientSecret。核心内部拆成多少个进程、各自监听
// 什么端口、etcd 怎么注册，都是队内拓扑，不出现在本仓 yaml 里。业务能力只有一套
// 正常 /api/... 契约，机器票 Bearer 由网关与业务面共同校验。
//
// 其它团队各自是独立的产品整体，仍各配一个 BaseURL 与凭据，登记在 RemoteProxy，
// 不与 A 主体混写。调用一律走对方正常 /api/... 契约，不经过任何 RPC 转 HTTP 的门面。
//
// 只存原值：不去空白、不削末尾斜杠，拼地址的规则由调用方自己保证（多一个斜杠就是 404）。
package commonconfig

const (
	// AuthClientCredentials OAuth2 客户端凭据换票，跨团队出站的标准方式。
	AuthClientCredentials = "client_credentials"
	// AuthInternalToken 静态 X-Internal-Token，仅 beaver-ai 的 py 智能体服务用。
	AuthInternalToken = "internal_token"
)

// Server A 主体（beaver-server）的唯一对外入口：gateway_api 地址 + 本团队一套凭据。
//
// 一个调用方团队就是一个 client；跨 account/message/relation/... 变的只是 URL 路径，
// 不是身份，所以凭据只在这里存一份，不按域复制。
type Server struct {
	BaseURL      string `json:",optional"`
	ClientID     string `json:",optional"`
	ClientSecret string `json:",optional"`
}

// Endpoint 出站被调方 S2S 端点项：域名 + 鉴权方式 + 凭据。
//
// Auth 单独留成字段而不是隐含约定，是为了让 yaml 把「怎么鉴权」写清楚；
// 目前只有 client_credentials 一种合法值，为空按 client_credentials 处理。
type Endpoint struct {
	BaseURL      string `json:",optional"`
	Auth         string `json:",optional"`
	ClientID     string `json:",optional"`
	ClientSecret string `json:",optional"`
}

// AgentEndpoint 智能体（beaver-ai 的 py 服务）S2S 注册项：静态令牌，无 OAuth 换票。
type AgentEndpoint struct {
	BaseURL       string `json:",optional"`
	Auth          string `json:",optional"`
	InternalToken string `json:",optional"`
}

// RemoteProxy 出站 S2S 端点注册表：只登记「其它团队」的产品入口。
//
// A 主体不在这里登记——它只有 Server 一个入口，按域列端口会让队内拓扑泄漏成外仓配置。
// 一个进程只跑一个服务，用不到的对端在 yaml 里留空即可（全部 optional），
// 所以五个仓共用同一份类型，不会出现「A 仓有这个字段、B 仓没有」的漂移。
type RemoteProxy struct {
	// ---- 其它团队 ----
	// Ai AI 服务（beaver-ai）。
	Ai Endpoint `json:",optional"`
	// Open 开放平台（beaver-open）。
	Open Endpoint `json:",optional"`
	// Moment 动态服务（beaver-social）。
	Moment Endpoint `json:",optional"`
	// Circle 圈子服务（beaver-social）。
	Circle Endpoint `json:",optional"`
	// Doc 在线文档服务（beaver-doc）。
	Doc Endpoint `json:",optional"`
	// Agent 智能体 py 服务（beaver-ai），静态 X-Internal-Token。
	Agent AgentEndpoint `json:",optional"`
}

// 各对端服务域名，由 Load 从服务自己的 yaml 灌入；该服务用不到的对端保持空。
var (
	// ServerUrl A 主体 gateway_api 唯一入口，remote/server 所有请求与换票都基于它。
	ServerUrl string

	AiUrl     string
	OpenUrl   string
	MomentUrl string
	CircleUrl string
	DocUrl    string
	AgentUrl  string
)

// Load 由各服务 NewServiceContext 在装配依赖前调一次，把 yaml 里的域名存进本包。
// 一个进程只跑一个服务，不存在多份 Load 交叉覆盖。
func Load(s Server, p RemoteProxy) {
	ServerUrl = s.BaseURL

	AiUrl = p.Ai.BaseURL
	OpenUrl = p.Open.BaseURL
	MomentUrl = p.Moment.BaseURL
	CircleUrl = p.Circle.BaseURL
	DocUrl = p.Doc.BaseURL
	AgentUrl = p.Agent.BaseURL
}
