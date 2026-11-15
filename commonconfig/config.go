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
// RemoteProxy 是唯一的出站注册表：A 主体（beaver-server 整体）登记为其中的 Beaver 项，
// 唯一入口是 gateway_api；其它团队作为并列 peer 各登记一个入口。
// 禁止再搞顶层独立出站块，也禁止把 A 主体按 account/message/relation/... 拆成多个
// BaseURL —— 队内多进程、etcd、各业务端口都是 beaver-server 的内部拓扑，不出现在外仓 yaml 里。
//
// 业务能力只有一套正常 /api/... 契约，机器票 Bearer 由网关与业务面共同校验；
// 一个调用方团队一套 ClientID/ClientSecret，变的只是路径而不是身份。
//
// 只存原值：不去空白、不削末尾斜杠，拼地址的规则由调用方自己保证（多一个斜杠就是 404）。
package commonconfig

const (
	// AuthClientCredentials OAuth2 客户端凭据换票，跨团队出站的标准方式。
	AuthClientCredentials = "client_credentials"
	// AuthInternalToken 静态 X-Internal-Token，仅 beaver-ai 的 py 智能体服务用。
	AuthInternalToken = "internal_token"
)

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

// RemoteProxy 出站 S2S 端点注册表：key 是对端「产品整体」，值是对方网关地址与凭据。
//
// Beaver 是 A 主体（唯一入口 gateway_api），其余是其它团队的产品整体，二者并列登记，
// 不再有顶层独立出站块。一个进程只跑一个服务，用不到的 peer 在 yaml 里留空即可
// （全部 optional），所以五个仓共用同一份类型，不会出现「A 仓有这个字段、B 仓没有」的漂移。
type RemoteProxy struct {
	// Beaver A 主体 beaver-server 整体：唯一入口 gateway_api。
	// 禁止把 account/message/relation/asset/notification/platform 拆成多个 BaseURL。
	Beaver Endpoint `json:",optional"`
	// ---- 其它团队 ----
	// Ai AI 服务（beaver-ai）。
	Ai Endpoint `json:",optional"`
	// Open 开放平台（beaver-open）。
	Open Endpoint `json:",optional"`
	// Social 社交服务（beaver-social）：圈子与动态同属一个产品整体，只有一个入口。
	Social Endpoint `json:",optional"`
	// Doc 在线文档服务（beaver-server-online）。
	Doc Endpoint `json:",optional"`
	// Agent 智能体 py 服务（beaver-ai），静态 X-Internal-Token。
	Agent AgentEndpoint `json:",optional"`
}

// 各对端网关域名，由 Load 从服务自己的 yaml 灌入；该服务用不到的对端保持空。
var (
	// BeaverUrl A 主体 gateway_api 唯一入口，remote/server 所有请求与换票都基于它。
	BeaverUrl string

	AiUrl     string
	OpenUrl   string
	SocialUrl string
	DocUrl    string
	AgentUrl  string
)

// Load 由各服务 NewServiceContext 在装配依赖前调一次，把 yaml 里的域名存进本包。
// 一个进程只跑一个服务，不存在多份 Load 交叉覆盖。
func Load(p RemoteProxy) {
	BeaverUrl = p.Beaver.BaseURL

	AiUrl = p.Ai.BaseURL
	OpenUrl = p.Open.BaseURL
	SocialUrl = p.Social.BaseURL
	DocUrl = p.Doc.BaseURL
	AgentUrl = p.Agent.BaseURL
}
