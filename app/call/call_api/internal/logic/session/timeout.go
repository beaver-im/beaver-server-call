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
 */

package session

import (
	"context"
	"time"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
	"gorm.io/gorm"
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

// StartRingTimeout 启动一次振铃超时兜底：到期后由 Load 幂等过期并收口会话。
// 进程重启后定时器会丢失，Load 在任意请求读路径上提供幂等兜底。
func StartRingTimeout(svcCtx *svc.ServiceContext, roomID string) {
	ttl := time.Duration(svcCtx.Config.Call.RingTimeoutSec) * time.Second
	time.AfterFunc(ttl, func() {
		_, _ = Load(context.Background(), svcCtx, roomID)
	})
}

// ExpireRinging 原子地把振铃超时（created_at 早于 now-timeout 且仍为 Calling）的参与者置为 Timeout。
// 返回本次被置超时的用户 ID。幂等：重复调用返回空列表，用于定时器回调与请求读路径兜底，
// 避免 call_api 重启后内存定时器丢失导致会话永久悬挂。
func ExpireRinging(ctx context.Context, svcCtx *svc.ServiceContext, roomID string, timeoutSec int) ([]string, error) {
	if timeoutSec <= 0 {
		timeoutSec = 30
	}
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
