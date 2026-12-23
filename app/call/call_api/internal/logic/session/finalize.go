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

	"github.com/go-redis/redis"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
	server "github.com/beaver-im/beaver-server-call/remote/server"
	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"
)

const (
	patchAttemptKeyPrefix = "call:patch:attempt:"
	patchMaxAttempts      = 5
	patchRetryStep        = 5 * time.Second
)

// Finalize 结束通话记录：更新会话终态并投递「锚点消息补丁」。
// 时长从 start_time（首个被叫接听时刻）到当前时间计算，不依赖 webhook 顺序；未接通则为 0。
// 已是终态时直接返回，避免重复补丁。
func Finalize(ctx context.Context, svcCtx *svc.ServiceContext, roomID string, status call_models.SessionStatus) error {
	logger := beaverlog.New("finalize_session", ctx)

	var row call_models.CallSession
	if err := svcCtx.DB.Where("room_id = ?", roomID).First(&row).Error; err != nil {
		logger.Error(model.LogMsg{
			Text: "查询通话会话失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
		return err
	}

	if call_models.IsTerminal(row.Status) {
		logger.Warn(model.LogMsg{
			Text: "通话已结束跳过重复处理",
			Data: map[string]any{"roomId": roomID, "status": row.Status},
		})
		return nil
	}

	now := time.Now()
	var duration int32
	if row.StartTime != nil {
		d := int32(now.Sub(*row.StartTime).Seconds())
		if d > 0 {
			duration = d
		}
	}
	updates := map[string]interface{}{
		"status":   status,
		"end_time": &now,
		"duration": duration,
	}
	// 原子条件更新：并发 Finalize 只有一个能成功写终态并广播补丁。
	res := svcCtx.DB.Model(&call_models.CallSession{}).
		Where("room_id = ? AND status = ?", roomID, call_models.SessionStatusCalling).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return nil
	}

	// 用 context.Background()：Finalize 常由延迟队列/异步回调触发，请求 ctx 可能已取消。
	// 补丁失败会进入 Redis 重试队列，不因单次 S2S 抖动导致锚点永远停在「进行中」。
	if err := RetryPatch(context.Background(), svcCtx, roomID); err != nil {
		logger.Error(model.LogMsg{
			Text: "投递通话状态补丁失败，已进入重试队列",
			Data: map[string]any{"roomId": roomID, "status": status, "err": err.Error()},
		})
	}

	logger.Info(model.LogMsg{
		Text: "结束通话记录成功",
		Data: map[string]any{
			"roomId":   roomID,
			"callerId": row.CallerID,
			"status":   status,
			"duration": duration,
		},
	})
	return nil
}

// RetryPatch 以 DB 终态为准投递锚点补丁，失败时递增退避重试次数并重新入队。
func RetryPatch(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) error {
	if err := sendAnchorPatch(ctx, svcCtx, roomID); err != nil {
		schedulePatchRetry(svcCtx, roomID)
		return err
	}
	_, _ = svcCtx.Redis.ZRem(PatchRetryZSetKey, roomID).Result()
	_, _ = svcCtx.Redis.Del(patchAttemptKeyPrefix + roomID).Result()
	return nil
}

func sendAnchorPatch(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) error {
	var row call_models.CallSession
	if err := svcCtx.DB.Where("room_id = ?", roomID).First(&row).Error; err != nil {
		return err
	}
	if !call_models.IsTerminal(row.Status) {
		return nil
	}
	// 发起时把 RoomID 同时当作锚点消息 ID，这里以 TargetMsgId 原地更新锚点状态，不占 seq。
	_, err := server.SendMsg(ctx, nil, &servertype.SendMsgReq{
		UserID:         row.CallerID,
		ConversationID: row.ConversationID,
		Msg: &servertype.Msg{
			Type:        9,
			TargetMsgID: row.RoomID,
			CallMsg: &servertype.CallMsg{
				RoomID:   row.RoomID,
				CallType: int32(row.CallType),
				CallMode: int32(row.CallMode),
				Status:   call_models.CallMsgStatus(row.Status),
				Duration: int64(row.Duration),
			},
		},
	})
	return err
}

func schedulePatchRetry(svcCtx *svc.ServiceContext, roomID string) {
	logger := beaverlog.New("schedule_patch_retry", context.Background())
	key := patchAttemptKeyPrefix + roomID
	attempt, err := svcCtx.Redis.Incr(key).Result()
	if err != nil {
		logger.Error(model.LogMsg{
			Text: "记录通话补丁重试次数失败", Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
		return
	}
	_ = svcCtx.Redis.Expire(key, time.Hour).Err()
	if attempt > patchMaxAttempts {
		logger.Error(model.LogMsg{
			Text: "通话状态补丁重试次数耗尽", Data: map[string]any{"roomId": roomID, "attempt": attempt},
		})
		return
	}
	deadline := time.Now().Add(time.Duration(attempt) * patchRetryStep)
	if err := svcCtx.Redis.ZAdd(PatchRetryZSetKey, redis.Z{
		Score:  float64(deadline.UnixMilli()),
		Member: roomID,
	}).Err(); err != nil {
		logger.Error(model.LogMsg{
			Text: "写入通话状态补丁重试队列失败", Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
	}
}
