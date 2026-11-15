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
	"context"

	"github.com/wsrh8888/beaver-call/app/call_rpc/internal/config"
	"beaver/core/coregorm"
	"beaver/core/coreredis"

	chat_rpc "beaver/app/message/message_rpc/types/chat_rpc"
	accttypes "beaver/app/account/account_rpc/types"
	"github.com/wsrh8888/beaver-call/remote/server"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

// CoreChat A 主体会话能力（S2S）。
type CoreChat interface {
	SendMsg(ctx context.Context, in *chat_rpc.SendMsgReq) (*chat_rpc.SendMsgRes, error)
}

// CoreUser A 主体用户能力（S2S）。
type CoreUser interface {
	UserInfo(ctx context.Context, in *accttypes.UserInfoReq) (*accttypes.UserInfoRes, error)
}

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
	// Server A 主体核心能力 S2S 出站客户端。
	ChatRpc CoreChat
	UserRpc CoreUser
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	rdb := coreredis.InitRedis(c.RedisConf.Addr, c.RedisConf.Password, c.RedisConf.Db)

	if c.Server.BaseURL == "" {
		panic("call_rpc Server.BaseURL 未配置（调 A 主体核心能力的出站端点）")
	}

	// A 主体核心能力走 S2S 出站客户端（跨团队必须走 API，不走 etcd gRPC）。
	core := server.New(c.Server)

	return &ServiceContext{
		Config:  c,
		DB:      mysqlDb,
		Redis:   rdb,
		ChatRpc: core,
		UserRpc: core,
	}
}
