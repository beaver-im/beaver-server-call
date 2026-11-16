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

package session

import (
	"context"
	"errors"
	"time"

	beaverlog "github.com/wsrh8888/beaver-server-call/pkg/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-call/pkg/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/svc"
	"github.com/wsrh8888/beaver-server-call/app/call_models"

	"gorm.io/gorm"
)

// UpdateParticipantStatus 更新参与者状态；记录不存在时按邀请/加入语义补建。
// 状态置为已接听时同时把会话置为进行中并写 start_time。
func UpdateParticipantStatus(ctx context.Context, svcCtx *svc.ServiceContext, roomID, userID string, status int32) error {
	logger := beaverlog.New("update_participant_status", ctx)

	err := svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var p call_models.CallParticipant
		err := tx.Where("room_id = ? AND user_id = ?", roomID, userID).First(&p).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		updates := map[string]interface{}{"status": status}
		if status == int32(call_models.ParticipantStatusJoined) {
			updates["join_time"] = &now
		} else if status >= int32(call_models.ParticipantStatusRejected) && status <= int32(call_models.ParticipantStatusLeft) {
			updates["leave_time"] = &now
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			var s call_models.CallSession
			tx.Where("room_id = ?", roomID).First(&s)

			role := int8(2) // 默认受邀者
			if s.CallerID == userID {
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

		if status == int32(call_models.ParticipantStatusJoined) {
			if err := tx.Model(&call_models.CallSession{}).
				Where("room_id = ?", roomID).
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

// UserStatus 查询用户是否在通话中（状态 1 呼叫中 / 2 已接听）。
// 返回的 roomID 非空表示用户所在房间。
func UserStatus(ctx context.Context, svcCtx *svc.ServiceContext, userID string) (bool, string, error) {
	var p call_models.CallParticipant
	err := svcCtx.DB.Where("user_id = ? AND status IN ?", userID, []int8{1, 2}).First(&p).Error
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
