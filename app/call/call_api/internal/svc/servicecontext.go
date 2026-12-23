/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package svc

import (
	"github.com/beaver-im/beaver-server-call/commonconfig"

	"github.com/beaver-im/beaver-server-call/core/coregorm"
	"github.com/beaver-im/beaver-server-call/core/coreredis"
	"github.com/beaver-im/beaver-server-call/core/corerocketmq"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/config"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/middleware"
	"github.com/beaver-im/beaver-server-call/remote/server"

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

	// 构造期 fail-closed：入站验票密钥没配，内部面整体不可用。
	// call_api 没有 client_credentials 换票端点，不签发机器票，因此不持有 S2S.Clients 注册表。
	if c.S2S.Secret == "" {
		panic("call_api S2S.Secret 未配置")
	}
	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：call 用到 A 主体四个域，解析后地址缺一就别启动（换票也走 account）。
	beaverAddrs := []struct{ name, addr string }{
		{"account", commonconfig.BeaverAccountUrl},
		{"message", commonconfig.BeaverMessageUrl},
		{"relation", commonconfig.BeaverRelationUrl},
		{"notification", commonconfig.BeaverNotificationUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("call_api RemoteProxy." + it.name + " 未配置或未发现")
		}
	}
	// fail-closed：客户端必须能连到 LiveKit 公网地址，内网 Host 不可下发。
	if c.LiveKit.PublicUrl == "" || c.LiveKit.ApiKey == "" || c.LiveKit.ApiSecret == "" {
		panic("call_api LiveKit.PublicUrl / ApiKey / ApiSecret 未配置")
	}
	// 业务参数缺省值（不配则用大厂常用值：30s 振铃、9 人上限、1 小时令牌）。
	if c.Call.RingTimeoutSec <= 0 {
		c.Call.RingTimeoutSec = 30
	}
	if c.Call.MaxParticipants <= 0 {
		c.Call.MaxParticipants = 9
	}
	if c.Call.TokenTTLSec <= 0 {
		c.Call.TokenTTLSec = 3600
	}

	server.Init(c.Name)

	return &ServiceContext{
		Config:   c,
		DB:       mysqlDb,
		Redis:    rdb,
		RocketMQ: mqClient,
		JwtS2s:   middleware.NewJwtS2sMiddleware(c).Handle,
	}
}
