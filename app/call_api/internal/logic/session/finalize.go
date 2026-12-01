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

package session

import (
	"context"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call_models"
	server "github.com/beaver-im/beaver-server-call/remote/server"
	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"

	"github.com/google/uuid"
)

// Finalize 结束通话记录：更新会话终态并按「锚点消息补丁」发一条聊天状态更新。
// 已是终态（3已结束/4未接听/5拒接）时直接返回，避免重复补丁。
func Finalize(ctx context.Context, svcCtx *svc.ServiceContext, roomID string, duration, status int32) error {
	logger := beaverlog.New("finalize_session", ctx)

	var row call_models.CallSession
	if err := svcCtx.DB.Where("room_id = ?", roomID).First(&row).Error; err != nil {
		logger.Error(model.LogMsg{
			Text: "查询通话会话失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
		return err
	}

	if row.Status == call_models.SessionStatusEnded ||
		row.Status == call_models.SessionStatusMissed ||
		row.Status == call_models.SessionStatusRejected {
		logger.Warn(model.LogMsg{
			Text: "通话已结束跳过重复处理",
			Data: map[string]any{"roomId": roomID, "status": row.Status},
		})
		return nil
	}

	now := time.Now()
	if err := svcCtx.DB.Model(&row).Updates(map[string]interface{}{
		"status":   int8(status),
		"end_time": &now,
		"duration": duration,
	}).Error; err != nil {
		logger.Error(model.LogMsg{
			Text: "更新通话会话状态失败",
			Data: map[string]any{"roomId": roomID, "status": status, "err": err.Error()},
		})
		return err
	}

	// 发起时把 RoomID 同时当作锚点消息 ID，这里以 TargetMsgId 追加状态补丁。
	_, _ = server.SendMsg(ctx, nil, &servertype.SendMsgReq{
		UserID:         row.CallerID,
		ConversationID: row.ConversationID,
		MessageID:      uuid.New().String(),
		Msg: &servertype.Msg{
			Type:        9,
			TargetMsgID: row.RoomID,
			CallMsg: &servertype.CallMsg{
				RoomID:   row.RoomID,
				CallType: int32(row.CallType),
				Status:   2,
				Duration: int64(duration),
			},
		},
	})

	logger.Info(model.LogMsg{
		Text: "结束通话记录成功",
		Data: map[string]interface{}{
			"roomId":   roomID,
			"callerId": row.CallerID,
			"status":   status,
			"duration": duration,
		},
	})
	return nil
}
