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

package svc

import (
	"github.com/wsrh8888/beaver-server-call/commonconfig"

	"beaver/common/zrpc_interceptor"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	"beaver/core/corerocketmq"
	"beaver/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/config"
	"github.com/wsrh8888/beaver-server-call/app/call_rpc/call"
	"github.com/wsrh8888/beaver-server-call/app/call_rpc/types/call_rpc"
	"github.com/wsrh8888/beaver-server-call/middleware/jwt"
	"github.com/wsrh8888/beaver-server-call/remote/server"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config   config.Config
	DB       *gorm.DB
	Redis    *redis.Client
	CallRpc  call_rpc.CallClient
	RocketMQ *corerocketmq.Client
	// InternalToken 内部编排面（/internal/*）的 S2S Bearer 验签闸门（受众 call:internal）。
	InternalToken rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	rdb := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.DB)
	mqClient := corerocketmq.InitRocketMQ(c.RocketMQ.Addr)
	beaverlog.SetRocketMQ(mqClient)

	// 构造期 fail-closed：S2S 密钥没配 / 注册表缺项，内部面整体不可用。
	if c.S2S.Secret == "" {
		panic("call_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("call_api S2S.Clients 未配置")
	}
	if c.RemoteProxy.Beaver.BaseURL == "" {
		panic("call_api RemoteProxy.Beaver.BaseURL 未配置（A 主体 gateway_api 唯一入口）")
	}

	// A 主体核心能力统一走 S2S 出站客户端（跨团队必须走 API，不走 etcd gRPC）。

	// 出站 S2S：Load 灌域名，各 remote 包 Init 只灌凭据。
	// logic 直接用包级函数（server.UserListInfo / ai.CreateAgentApp），svc 不持有任何客户端。
	commonconfig.Load(c.RemoteProxy)
	server.Init(c.RemoteProxy.Beaver.ClientID, c.RemoteProxy.Beaver.ClientSecret)

	return &ServiceContext{
		Config:        c,
		DB:            mysqlDb,
		Redis:         rdb,
		CallRpc:       call.NewCall(zrpc.MustNewClient(c.CallRpc, zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor))),
		RocketMQ:      mqClient,
		InternalToken: jwt.NewS2S(c.S2S.Secret, "call:internal"),
	}
}
