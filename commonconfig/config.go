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

// Package commonconfig 出站 S2S 端点注册表（仓级共享，四个仓内容完全一致）。
//
// RemoteProxy 是唯一的出站注册表：团队名（beaver/social/doc/open/ai）直接作为子键，
// 每个团队下是 ClientSecret + Services：
//   - ClientSecret 是该团队一套 client_credentials，换一次票即可打该团队下所有服务；
//   - Services 的每个 key 是一个服务/项目，value 是该服务 api 的内网直连显式地址
//     （形如 http://127.0.0.1:20100）。不走服务发现，地址全部在配置里写死。
//
// 团队在本项目是稳定集合，go-zero 配置按 json tag 强类型绑定（不收未知键到 map），
// 因此团队用固定命名字段。加服务只改 yaml 的 Services；加团队才改本结构体。
// 四个仓共用同一份类型，不会出现结构漂移。
//
// 出站身份一律取本服务名（c.Name），密钥只配在团队级、绝不进 etcd（etcd 全网可读）。
// 业务能力只有一套正常 /api/... 契约，机器票由业务面 JwtS2s 直接校验，不经网关。
package commonconfig

import "sync"

const (
	// AuthClientCredentials OAuth2 客户端凭据换票，跨团队出站的标准方式。
	AuthClientCredentials = "client_credentials"
)

// TeamConfig 一个团队（产品整体）的出站登记：一套密钥 + 若干服务地址。
type TeamConfig struct {
	// ClientSecret 该团队的出站凭据，换一次票可打该团队下所有服务。
	// 出站身份（client_id）取本服务名 c.Name，不在配置里重复声明，也不进 etcd。
	ClientSecret string `json:",optional"`
	// Services 服务/项目名 → 内网直连地址（形如 http://127.0.0.1:20100）。
	Services map[string]string `json:",optional"`
}

// RemoteProxy 出站 S2S 端点注册表。
//
// 团队名直接作为子键，团队下是密钥 + 服务地址表，地址全部显式配置、不经服务发现。
type RemoteProxy struct {
	// 以下团队名作为子键：一套 client_credentials + 若干服务地址。
	Beaver TeamConfig `json:",optional"`
	Social TeamConfig `json:",optional"`
	Doc    TeamConfig `json:",optional"`
	Open   TeamConfig `json:",optional"`
	Ai     TeamConfig `json:",optional"`
	// Observability 日志可观测性独立仓（增值服务，不属于 A 主体核心）。
	Observability TeamConfig `json:",optional"`
}

// teams 把固定命名字段汇总成 team → TeamConfig，供 TeamSecret 按团队名索引。
func (p RemoteProxy) teams() map[string]TeamConfig {
	return map[string]TeamConfig{
		"beaver":        p.Beaver,
		"social":        p.Social,
		"doc":           p.Doc,
		"open":          p.Open,
		"ai":            p.Ai,
		"observability": p.Observability,
	}
}

// current 保存本次 Load 的注册表，供 TeamSecret 查询。一个进程只 Load 一次。
var current = struct {
	sync.RWMutex
	p RemoteProxy
}{}

// 各服务地址，由 Load 从服务自己的 yaml 灌入；调用点仍用这些稳定的变量名拼路径，
// 因此新增服务不需要改业务函数，只改 yaml。用不到的保持空。
var (
	// Beaver 团队（A 主体 beaver-server）各域 api 内网地址。
	BeaverAccountUrl      string
	BeaverRelationUrl     string
	BeaverMessageUrl      string
	BeaverAssetUrl        string
	BeaverNotificationUrl string
	BeaverPlatformUrl     string

	// 其它团队（产品整体）的入口地址。
	AiUrl     string
	OpenUrl   string
	SocialUrl string
	DocUrl    string
	// ObservabilityUrl 日志可观测性独立仓 api 内网直连地址。
	ObservabilityUrl string
)

// Load 由各服务 NewServiceContext 在装配依赖前调一次。
//
// 把配置解析成上面的稳定地址变量。地址全部在 yaml 里显式写死，不经服务发现；
// 一个进程只跑一个服务，不存在交叉覆盖。
func Load(p RemoteProxy) {
	current.Lock()
	current.p = p
	current.Unlock()

	beaver := p.Beaver.Services
	BeaverAccountUrl = beaver["account"]
	BeaverRelationUrl = beaver["relation"]
	BeaverMessageUrl = beaver["message"]
	BeaverAssetUrl = beaver["asset"]
	BeaverNotificationUrl = beaver["notification"]
	BeaverPlatformUrl = beaver["platform"]

	AiUrl = p.Ai.Services["agent"]
	OpenUrl = p.Open.Services["open"]
	SocialUrl = p.Social.Services["social"]
	DocUrl = p.Doc.Services["office"]
	ObservabilityUrl = p.Observability.Services["observability"]
}

// TeamSecret 返回团队级出站密钥。调用方用它做 client_credentials 换票。
func TeamSecret(team string) string {
	current.RLock()
	defer current.RUnlock()
	return current.p.teams()[team].ClientSecret
}
