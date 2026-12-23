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

// Package session 通话会话的业务实现（create / get / participants）。
//
// 原 call_rpc 的通话编排已并入本域 API 进程：HTTP logic 与后台定时器直接调本包，
// 不再有独立 gRPC 进程与 pb 出入参。本包只写业务（DB），不做入参校验。
package session

import (
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"

	"gorm.io/gorm"
)

// Participant 参与者快照（业务内部结构，不绑定任何传输协议）。
type Participant struct {
	UserID string
	Status int32
}

// Session 通话会话快照。
type Session struct {
	RoomID         string
	CallerID       string
	CallType       int32
	CallMode       int32
	Status         int32
	Started        bool // start_time 非空，即至少有过一名受邀者接听
	ParticipantIDs []string
	ConversationID string
}

// CreateParams 创建通话会话的入参。
type CreateParams struct {
	RoomID         string
	CallerID       string
	TargetID       string // 私聊为对方ID，群聊为群ID
	CallType       int32  // 1-私聊 2-群聊
	CallMode       int32  // 1-语音 2-视频
	ConversationID string
}

// Create 创建通话会话并初始化参与者名单。
// 发起者直接置为已接听（role=1）；私聊同时建一条待接听的受邀者（role=2）；
// 群聊初始化只有发起人，其余成员走 Invite/AddMember 加入。
func Create(ctx context.Context, svcCtx *svc.ServiceContext, p CreateParams) ([]Participant, error) {
	logger := beaverlog.New("create_session", ctx)
	var participants []Participant

	err := svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		row := &call_models.CallSession{
			RoomID:         p.RoomID,
			CallerID:       p.CallerID,
			CallType:       int8(p.CallType),
			CallMode:       int8(p.CallMode),
			ConversationID: p.ConversationID,
			Status:         call_models.SessionStatusCalling,
		}
		if err := tx.Create(row).Error; err != nil {
			return err
		}

		caller := &call_models.CallParticipant{
			RoomID: p.RoomID,
			UserID: p.CallerID,
			Status: call_models.ParticipantStatusJoined,
			Role:   1,
		}
		if err := tx.Create(caller).Error; err != nil {
			return err
		}
		participants = append(participants, Participant{
			UserID: p.CallerID,
			Status: int32(call_models.ParticipantStatusJoined),
		})

		if p.CallType == 1 {
			target := &call_models.CallParticipant{
				RoomID: p.RoomID,
				UserID: p.TargetID,
				Status: call_models.ParticipantStatusCalling,
				Role:   2,
			}
			if err := tx.Create(target).Error; err != nil {
				return err
			}
			participants = append(participants, Participant{
				UserID: p.TargetID,
				Status: int32(call_models.ParticipantStatusCalling),
			})
		}
		return nil
	})
	if err != nil {
		logger.Error(model.LogMsg{
			Text: "创建通话会话失败",
			Data: map[string]any{"roomId": p.RoomID, "callerId": p.CallerID, "callType": p.CallType, "err": err.Error()},
		})
		return nil, err
	}

	logger.Info(model.LogMsg{
		Text: "创建通话会话成功",
		Data: map[string]interface{}{
			"roomId":   p.RoomID,
			"callerId": p.CallerID,
			"callType": p.CallType,
		},
	})
	return participants, nil
}

// Get 取会话基础信息（含参与者 ID 列表）。
func Get(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) (*Session, error) {
	var row call_models.CallSession
	if err := svcCtx.DB.Where("room_id = ?", roomID).First(&row).Error; err != nil {
		beaverlog.New("get_session", ctx).Error(model.LogMsg{
			Text: "查询通话会话失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
		return nil, err
	}

	var participantIDs []string
	svcCtx.DB.Model(&call_models.CallParticipant{}).
		Where("room_id = ?", roomID).
		Pluck("user_id", &participantIDs)

	return &Session{
		RoomID:         row.RoomID,
		CallerID:       row.CallerID,
		CallType:       int32(row.CallType),
		CallMode:       int32(row.CallMode),
		Status:         int32(row.Status),
		Started:        row.StartTime != nil,
		ParticipantIDs: participantIDs,
		ConversationID: row.ConversationID,
	}, nil
}

// ActiveByConversation 查询会话是否已有进行中的通话。
func ActiveByConversation(ctx context.Context, svcCtx *svc.ServiceContext, conversationID string) (string, bool, error) {
	var row call_models.CallSession
	err := svcCtx.DB.Where("conversation_id = ? AND status = ?", conversationID, call_models.SessionStatusCalling).
		First(&row).Error
	if err == nil {
		return row.RoomID, true, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	beaverlog.New("active_by_conversation", ctx).Error(model.LogMsg{
		Text: "查询会话进行中通话失败",
		Data: map[string]any{"conversationId": conversationID, "err": err.Error()},
	})
	return "", false, err
}

// Participants 取房间参与者列表及状态。
func Participants(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) ([]Participant, error) {
	var rows []call_models.CallParticipant
	if err := svcCtx.DB.Where("room_id = ?", roomID).Find(&rows).Error; err != nil {
		beaverlog.New("get_participants", ctx).Error(model.LogMsg{
			Text: "查询通话参与者列表失败",
			Data: map[string]any{"roomId": roomID, "err": err.Error()},
		})
		return nil, err
	}

	out := make([]Participant, 0, len(rows))
	for _, p := range rows {
		out = append(out, Participant{UserID: p.UserID, Status: int32(p.Status)})
	}
	return out, nil
}
