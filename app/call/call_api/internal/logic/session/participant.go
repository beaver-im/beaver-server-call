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
	"errors"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"

	"gorm.io/gorm"
)

// UpdateParticipantStatus 更新参与者状态；记录不存在时按邀请/加入语义补建。
// 状态置为已接听时同时把会话置为进行中并写 start_time。
func UpdateParticipantStatus(ctx context.Context, svcCtx *svc.ServiceContext, roomID, userID string, status int32) error {
	logger := beaverlog.New("update_participant_status", ctx)

	err := svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var s call_models.CallSession
		if err := tx.Where("room_id = ?", roomID).First(&s).Error; err != nil {
			return err
		}
		if call_models.IsTerminal(s.Status) {
			return errors.New("通话已结束")
		}

		var p call_models.CallParticipant
		err := tx.Where("room_id = ? AND user_id = ?", roomID, userID).First(&p).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		isCaller := s.CallerID == userID

		updates := map[string]interface{}{"status": status}
		switch call_models.ParticipantStatus(status) {
		case call_models.ParticipantStatusCalling:
			updates["leave_time"] = nil
		case call_models.ParticipantStatusJoined:
			updates["join_time"] = &now
			updates["leave_time"] = nil
		case call_models.ParticipantStatusRejected, call_models.ParticipantStatusTimeout, call_models.ParticipantStatusLeft:
			updates["leave_time"] = &now
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			role := int8(2) // 默认受邀者
			if isCaller {
				role = 1
			}
			row := call_models.CallParticipant{
				RoomID: roomID,
				UserID: userID,
				Status: call_models.ParticipantStatus(status),
				Role:   role,
			}
			if status == int32(call_models.ParticipantStatusJoined) {
				row.JoinTime = &now
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&p).Updates(updates).Error; err != nil {
			return err
		}

		// 通话时长以首个受邀者接听时刻为起点，群聊后续加入不覆盖 start_time。
		if status == int32(call_models.ParticipantStatusJoined) && !isCaller {
			if err := tx.Model(&call_models.CallSession{}).
				Where("room_id = ? AND start_time IS NULL", roomID).
				Updates(map[string]interface{}{
					"status":     call_models.SessionStatusCalling,
					"start_time": &now,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		logger.Error(model.LogMsg{
			Text: "更新通话参与者状态失败",
			Data: map[string]any{"roomId": roomID, "userId": userID, "status": status, "err": err.Error()},
		})
		return err
	}

	logger.Info(model.LogMsg{
		Text: "更新通话参与者状态成功",
		Data: map[string]interface{}{"roomId": roomID, "userId": userID, "status": status},
	})
	return nil
}

// UserStatus 查询用户是否在其它**未结束**通话中（参与者状态 1 呼叫中 / 2 已接听）。
// 关联 CallSession 过滤终态，避免终态会话里残留的 participant 状态造成误判忙线；
// excludeRoomID 用于排除本通话。
func UserStatus(ctx context.Context, svcCtx *svc.ServiceContext, userID, excludeRoomID string) (bool, string, error) {
	var p call_models.CallParticipant
	query := svcCtx.DB.Table("call_participants AS p").
		Joins("JOIN call_sessions AS s ON s.room_id = p.room_id").
		Where("p.user_id = ? AND p.status IN ? AND s.status = ?",
			userID, []int8{1, 2}, call_models.SessionStatusCalling).
		Select("p.*")
	if excludeRoomID != "" {
		query = query.Where("p.room_id <> ?", excludeRoomID)
	}
	err := query.First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, "", nil
		}
		beaverlog.New("get_user_status", ctx).Error(model.LogMsg{
			Text: "查询用户通话状态失败",
			Data: map[string]any{"userId": userID, "err": err.Error()},
		})
		return false, "", err
	}
	return true, p.RoomID, nil
}
