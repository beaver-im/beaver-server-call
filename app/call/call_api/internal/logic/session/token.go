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

package session

import (
	"time"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/livekit/protocol/auth"
)

// GenerateLiveKitToken 统一签发 LiveKit 房间令牌，TTL 由 Call.TokenTTLSec 控制。
func GenerateLiveKitToken(svcCtx *svc.ServiceContext, userID, roomID string) (string, error) {
	at := auth.NewAccessToken(svcCtx.Config.LiveKit.ApiKey, svcCtx.Config.LiveKit.ApiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     roomID,
	}
	at.AddGrant(grant).SetIdentity(userID).SetValidFor(time.Duration(svcCtx.Config.Call.TokenTTLSec) * time.Second)
	return at.ToJWT()
}

// LiveKitPublicURL 客户端可达的 LiveKit 地址（启动时已 fail-closed 校验非空）。
func LiveKitPublicURL(svcCtx *svc.ServiceContext) string {
	return svcCtx.Config.LiveKit.PublicUrl
}
