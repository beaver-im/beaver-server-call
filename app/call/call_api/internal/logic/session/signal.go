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
	"context"
	"time"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	mqwsconst "github.com/beaver-im/beaver-server-call/common/const/mqwsconst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsCommandConst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsTypeConst"
	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"
)

// SendCallSignal 通过 RocketMQ → WS 下发一条通话瞬时信令（不入库）。
// 固定使用 context.Background()：信令多由 goroutine / 定时器发送，请求 ctx 返回即取消会导致静默丢消息。
func SendCallSignal(svcCtx *svc.ServiceContext, senderID, targetID, roomID, convID, signalType string, extra map[string]interface{}) {
	if targetID == "" {
		return
	}
	body := map[string]interface{}{
		"type":   signalType,
		"userId": senderID,
		"roomId": roomID,
	}
	for k, v := range extra {
		body[k] = v
	}
	payload := map[string]interface{}{
		"command":        wsCommandConst.CALL,
		"type":           wsTypeConst.CallReceive,
		"senderId":       senderID,
		"targetId":       targetID,
		"body":           body,
		"conversationId": convID,
	}
	if err := svcCtx.RocketMQ.SendMessage(context.Background(), mqwsconst.TopicRealtimeSync, payload); err != nil {
		beaverlog.New("send_call_signal", context.Background()).Error(model.LogMsg{
			Text: "发送通话信令失败",
			Data: map[string]interface{}{
				"roomId": roomID, "targetId": targetID, "signalType": signalType, "err": err.Error(),
			},
		})
	}
}

// BroadcastCallSignal 给一组目标发同一条信令（含自己的其他设备）。
func BroadcastCallSignal(svcCtx *svc.ServiceContext, senderID string, targets []string, roomID, convID, signalType string, extra map[string]interface{}) {
	for _, uid := range targets {
		SendCallSignal(svcCtx, senderID, uid, roomID, convID, signalType, extra)
	}
}

// CallTimestamp 信令时间戳（秒）。
func CallTimestamp() int64 {
	return time.Now().Unix()
}
