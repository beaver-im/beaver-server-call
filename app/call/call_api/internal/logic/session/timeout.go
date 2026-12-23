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
	"strconv"
	"time"

	"github.com/go-redis/redis"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"
	"gorm.io/gorm"
)

const (
	// RingTimeoutZSetKey 振铃超时延迟队列：score=到期毫秒时间戳，member=roomId。
	RingTimeoutZSetKey = "call:ring:timeout"
	// PatchRetryZSetKey 通话锚点补丁重试队列：score=下次重试毫秒时间戳，member=roomId。
	PatchRetryZSetKey = "call:patch:retry"
	workerInterval    = time.Second
)

// ParticipantState 房间参与者状态汇总，用于判定通话是否应自然结单。
type ParticipantState struct {
	Calling int
	Joined  int
	ByUser  map[string]call_models.ParticipantStatus
}

// State 读取当前参与者状态分布。
func State(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) (ParticipantState, error) {
	var rows []call_models.CallParticipant
	if err := svcCtx.DB.Where("room_id = ?", roomID).Find(&rows).Error; err != nil {
		return ParticipantState{}, err
	}
	st := ParticipantState{ByUser: make(map[string]call_models.ParticipantStatus, len(rows))}
	for _, p := range rows {
		st.ByUser[p.UserID] = p.Status
		switch p.Status {
		case call_models.ParticipantStatusCalling:
			st.Calling++
		case call_models.ParticipantStatusJoined:
			st.Joined++
		}
	}
	return st, nil
}

// StartRingTimeout 把房间最早到期的振铃时间写入 Redis 延迟队列，到期由各实例幂等消费；
// 同一房间多次邀请（不同 created_at）时保留更早的到期时间，处理完再由 ScheduleNextRingTimeout 续排。
func StartRingTimeout(svcCtx *svc.ServiceContext, roomID string) {
	deadline := time.Now().Add(time.Duration(svcCtx.Config.Call.RingTimeoutSec) * time.Second).UnixMilli()
	if existing, err := svcCtx.Redis.ZScore(RingTimeoutZSetKey, roomID).Result(); err == nil && int64(existing) <= deadline {
		return
	}
	if err := svcCtx.Redis.ZAdd(RingTimeoutZSetKey, redis.Z{
		Score:  float64(deadline),
		Member: roomID,
	}).Err(); err != nil {
		beaverlog.New("schedule_ring_timeout", context.Background()).Error(model.LogMsg{
			Text: "写入振铃超时队列失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
	}
}

// ScheduleNextRingTimeout 按房间内仍处于振铃中最早的 created_at 续排下一次超时；无振铃成员则移除队列项。
func ScheduleNextRingTimeout(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) {
	var sess call_models.CallSession
	if err := svcCtx.DB.Where("room_id = ?", roomID).First(&sess).Error; err != nil || call_models.IsTerminal(sess.Status) {
		_, _ = svcCtx.Redis.ZRem(RingTimeoutZSetKey, roomID).Result()
		return
	}
	var earliest call_models.CallParticipant
	err := svcCtx.DB.Where("room_id = ? AND status = ?", roomID, call_models.ParticipantStatusCalling).
		Order("created_at ASC").First(&earliest).Error
	if err != nil {
		_, _ = svcCtx.Redis.ZRem(RingTimeoutZSetKey, roomID).Result()
		return
	}
	deadline := time.Time(earliest.CreatedAt).Add(time.Duration(svcCtx.Config.Call.RingTimeoutSec) * time.Second).UnixMilli()
	if err := svcCtx.Redis.ZAdd(RingTimeoutZSetKey, redis.Z{
		Score:  float64(deadline),
		Member: roomID,
	}).Err(); err != nil {
		beaverlog.New("schedule_ring_timeout", ctx).Error(model.LogMsg{
			Text: "续排振铃超时队列失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
	}
}

// StartTimeoutWorker 启动 Redis 延迟队列消费循环（多实例通过 ZRem 抢占，处理幂等）。
func StartTimeoutWorker(svcCtx *svc.ServiceContext) {
	go func() {
		ticker := time.NewTicker(workerInterval)
		defer ticker.Stop()
		for range ticker.C {
			ctx := context.Background()
			processRingTimeouts(ctx, svcCtx)
			processPatchRetries(ctx, svcCtx)
		}
	}()
}

func processRingTimeouts(ctx context.Context, svcCtx *svc.ServiceContext) {
	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	items, err := svcCtx.Redis.ZRangeByScore(RingTimeoutZSetKey, redis.ZRangeBy{Min: "-inf", Max: now}).Result()
	if err != nil {
		beaverlog.New("ring_timeout_worker", ctx).Error(model.LogMsg{
			Text: "读取振铃超时队列失败", Data: map[string]any{"err": err.Error()},
		})
		return
	}
	for _, roomID := range items {
		claimed, err := svcCtx.Redis.ZRem(RingTimeoutZSetKey, roomID).Result()
		if err != nil || claimed == 0 {
			continue
		}
		if _, err := Load(ctx, svcCtx, roomID); err != nil {
			// 消费失败则 5 秒后重入队，避免定时任务静默丢失。
			_ = svcCtx.Redis.ZAdd(RingTimeoutZSetKey, redis.Z{
				Score:  float64(time.Now().Add(5 * time.Second).UnixMilli()),
				Member: roomID,
			}).Err()
			continue
		}
		ScheduleNextRingTimeout(ctx, svcCtx, roomID)
	}
}

func processPatchRetries(ctx context.Context, svcCtx *svc.ServiceContext) {
	now := strconv.FormatInt(time.Now().UnixMilli(), 10)
	items, err := svcCtx.Redis.ZRangeByScore(PatchRetryZSetKey, redis.ZRangeBy{Min: "-inf", Max: now}).Result()
	if err != nil {
		beaverlog.New("patch_retry_worker", ctx).Error(model.LogMsg{
			Text: "读取通话状态补丁重试队列失败", Data: map[string]any{"err": err.Error()},
		})
		return
	}
	for _, roomID := range items {
		claimed, err := svcCtx.Redis.ZRem(PatchRetryZSetKey, roomID).Result()
		if err != nil || claimed == 0 {
			continue
		}
		_ = RetryPatch(ctx, svcCtx, roomID)
	}
}

// ExpireRinging 原子地把振铃超时（created_at 早于 now-timeout 且仍为 Calling）的参与者置为 Timeout。
// 返回本次被置超时的用户 ID。幂等：重复调用返回空列表，用于延迟队列多实例消费。
func ExpireRinging(ctx context.Context, svcCtx *svc.ServiceContext, roomID string, timeoutSec int) ([]string, error) {
	deadline := time.Now().Add(-time.Duration(timeoutSec) * time.Second)
	var timedOut []string

	err := svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		var rows []call_models.CallParticipant
		if err := tx.Where("room_id = ? AND status = ? AND created_at <= ?",
			roomID, call_models.ParticipantStatusCalling, deadline).Find(&rows).Error; err != nil {
			return err
		}
		for _, p := range rows {
			now := time.Now()
			res := tx.Model(&call_models.CallParticipant{}).
				Where("id = ? AND status = ?", p.ID, call_models.ParticipantStatusCalling).
				Updates(map[string]interface{}{
					"status":     call_models.ParticipantStatusTimeout,
					"leave_time": &now,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				timedOut = append(timedOut, p.UserID)
			}
		}
		return nil
	})
	return timedOut, err
}
