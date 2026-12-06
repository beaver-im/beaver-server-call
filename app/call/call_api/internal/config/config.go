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
 */

package config

import (
	"github.com/beaver-im/beaver-server-call/commonconfig"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Etcd          commonconfig.EtcdConf
	AdvertiseHost string // 注册到 etcd 的广播地址；留空时读 POD_IP，再退回监听 host
	Redis         struct {
		Addr     string
		Password string
		DB       int
	}
	LiveKit struct {
		Host      string
		ApiKey    string
		ApiSecret string
	}
	RocketMQ struct {
		Addr      string
		AccessKey string `json:",optional"`
		SecretKey string `json:",optional"`
	}
	// RemoteProxy 唯一出站注册表：按团队 → 服务两层登记内网直连地址，不经网关。
	// 服务地址统一从 RemoteProxy 团队子键解析；remote/server 按域稳定变量拼 /api/... 路径。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid）。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站验票密钥（call_api 只验票、不签发机器票，没有 client_credentials 注册表），fail-closed。
	S2S struct {
		Secret string `json:",optional"`
	}
}
