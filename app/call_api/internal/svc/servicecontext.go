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

	"github.com/wsrh8888/beaver-server-call/core/coregorm"
	"github.com/wsrh8888/beaver-server-call/core/coreredis"
	"github.com/wsrh8888/beaver-server-call/core/corerocketmq"
	"github.com/wsrh8888/beaver-server-call/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/config"
	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/middleware"
	"github.com/wsrh8888/beaver-server-call/remote/server"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// ServiceContext 通话域唯一进程的上下文：HTTP 服务直接持有 DB / Redis / MQ，
// 通话编排（原 call_rpc）已并入本进程，不再有 zrpc 客户端。
type ServiceContext struct {
	Config   config.Config
	DB       *gorm.DB
	Redis    *redis.Client
	JwtS2s   rest.Middleware
	RocketMQ *corerocketmq.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	rdb := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.DB)
	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})
	beaverlog.SetRocketMQ(mqClient)

	// 构造期 fail-closed：入站验票密钥没配，内部面整体不可用。
	// call_api 没有 client_credentials 换票端点，不签发机器票，因此不持有 S2S.Clients 注册表。
	if c.S2S.Secret == "" {
		panic("call_api S2S.Secret 未配置")
	}
	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：call 用到 A 主体四个域，解析后地址缺一就别启动（换票也走 account 域）。
	// 在 Load 之后校验：出站地址由 Load 从 RemoteProxy 显式配置灌入。
	beaverAddrs := []struct{ name, addr string }{
		{"Account", commonconfig.BeaverAccountUrl},
		{"Message", commonconfig.BeaverMessageUrl},
		{"Relation", commonconfig.BeaverRelationUrl},
		{"Notification", commonconfig.BeaverNotificationUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("call_api RemoteProxy.Beaver.Services." + it.name + " 未配置或未发现")
		}
	}

	// A 主体核心能力统一走 S2S 出站客户端（跨团队必须走 API，不走 etcd gRPC）。
	// logic 直接用包级函数（server.UserListInfo / ai.CreateAgent），svc 不持有任何客户端。
	server.Init(c.Name, commonconfig.TeamSecret("beaver"))

	return &ServiceContext{
		Config:   c,
		DB:       mysqlDb,
		Redis:    rdb,
		RocketMQ: mqClient,
		JwtS2s:   middleware.NewJwtS2sMiddleware(c).Handle,
	}
}
