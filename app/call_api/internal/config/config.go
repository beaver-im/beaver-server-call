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

package config

import (
	"github.com/wsrh8888/beaver-server-call/commonconfig"
	"github.com/wsrh8888/beaver-server-call/middleware/jwt"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Auth struct {
		AccessSecret string
		AccessExpire int
	}
	Mysql struct {
		DataSource string
	}
	Etcd  string
	Redis struct {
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
		Addr string
	}
	// CallRpc 同团队仓内 gRPC（call_api -> call_rpc），允许走 etcd。
	CallRpc zrpc.RpcClientConf
	// RemoteProxy 唯一出站注册表：Beaver 是 A 主体 gateway_api 唯一入口，其余为其它团队。
	// 队内多进程、etcd、各业务端口都不在此登记；remote/server 只基于 BeaverUrl 拼 /api/... 路径。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// S2S 入站凭据（被调方，也是凭据发放方），fail-closed。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]jwt.ClientEntry `json:",optional"`
	}
}
