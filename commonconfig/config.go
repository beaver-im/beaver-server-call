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

// Package commonconfig 出站 S2S 端点注册表（仓级共享）。
//
// RemoteProxy 按服务扁平登记：每个子键是对端服务短名，含 BaseURL + 该对端签发的 ClientSecret。
package commonconfig

const (
	AuthClientCredentials = "client_credentials"
)

// Endpoint 出站被调方：域名 + 该对端签发的换票凭据。
type Endpoint struct {
	BaseURL      string `json:",optional"`
	Auth         string `json:",optional"`
	ClientSecret string `json:",optional"`
}

// RemoteProxy 出站注册表：yaml 键 = 对端服务短名。
type RemoteProxy struct {
	Account       Endpoint `json:"account,optional"`
	Relation      Endpoint `json:"relation,optional"`
	Message       Endpoint `json:"message,optional"`
	Asset         Endpoint `json:"asset,optional"`
	Notification  Endpoint `json:"notification,optional"`
	Platform      Endpoint `json:"platform,optional"`
	Open          Endpoint `json:"open,optional"`
	Social        Endpoint `json:"social,optional"`
	Doc           Endpoint `json:"office,optional"`
	Agent         Endpoint `json:"agent,optional"`
	Observability Endpoint `json:"observability,optional"`
	Push          Endpoint `json:"push,optional"`
}

var (
	BeaverAccountUrl      string
	BeaverRelationUrl     string
	BeaverMessageUrl      string
	BeaverAssetUrl        string
	BeaverNotificationUrl string
	BeaverPlatformUrl     string

	BeaverAccountSecret      string
	BeaverRelationSecret     string
	BeaverMessageSecret      string
	BeaverAssetSecret        string
	BeaverNotificationSecret string
	BeaverPlatformSecret     string

	AgentUrl            string
	OpenUrl          string
	SocialUrl        string
	DocUrl           string
	ObservabilityUrl string
	PushUrl          string

	AgentSecret            string
	OpenSecret          string
	SocialSecret        string
	DocSecret           string
	ObservabilitySecret string
	PushSecret          string
)

// Load 灌入各对端 BaseURL 与 ClientSecret。
func Load(p RemoteProxy) {
	BeaverAccountUrl = p.Account.BaseURL
	BeaverRelationUrl = p.Relation.BaseURL
	BeaverMessageUrl = p.Message.BaseURL
	BeaverAssetUrl = p.Asset.BaseURL
	BeaverNotificationUrl = p.Notification.BaseURL
	BeaverPlatformUrl = p.Platform.BaseURL

	BeaverAccountSecret = p.Account.ClientSecret
	BeaverRelationSecret = p.Relation.ClientSecret
	BeaverMessageSecret = p.Message.ClientSecret
	BeaverAssetSecret = p.Asset.ClientSecret
	BeaverNotificationSecret = p.Notification.ClientSecret
	BeaverPlatformSecret = p.Platform.ClientSecret

	AgentUrl = p.Agent.BaseURL
	OpenUrl = p.Open.BaseURL
	SocialUrl = p.Social.BaseURL
	DocUrl = p.Doc.BaseURL
	ObservabilityUrl = p.Observability.BaseURL
	PushUrl = p.Push.BaseURL

	AgentSecret = p.Agent.ClientSecret
	OpenSecret = p.Open.ClientSecret
	SocialSecret = p.Social.ClientSecret
	DocSecret = p.Doc.ClientSecret
	ObservabilitySecret = p.Observability.ClientSecret
	PushSecret = p.Push.ClientSecret
}
