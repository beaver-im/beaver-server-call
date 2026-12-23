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

package logic

import (
	"context"
	"errors"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"
	"github.com/beaver-im/beaver-server-call/utils/conversation"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
	server "github.com/beaver-im/beaver-server-call/remote/server"
	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"

	"github.com/google/uuid"
)

type StartCallLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 发起音视频通话
func NewStartCallLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StartCallLogic {
	return &StartCallLogic{
		ctx:    ctx,
		logger: beaverlog.New("start_call", ctx),
		svcCtx: svcCtx,
	}
}

func (l *StartCallLogic) StartCall(req *types.StartCallReq) (resp *types.StartCallRes, err error) {
	convID := req.ConversationId
	if req.CallMode != 1 && req.CallMode != 2 {
		return nil, errors.New("无效的通话模式")
	}
	// 1. 会话类型与 CallType 必须一致，禁止用私聊会话发起群聊通话或反之。
	if conversation.GetConversationType(convID) != int(req.CallType) {
		return nil, errors.New("通话类型与会话类型不匹配")
	}
	members, err := session.ConversationMemberSet(l.ctx, l.svcCtx, convID)
	if err != nil {
		return nil, err
	}
	if _, ok := members[req.UserID]; !ok {
		return nil, errors.New("非会话成员，无法发起通话")
	}
	// 同一会话只允许一场进行中的通话，避免群聊重复开房或私聊残留并发房间。
	if activeRoomID, active, err := session.ActiveByConversation(l.ctx, l.svcCtx, convID); err != nil {
		return nil, err
	} else if active {
		l.logger.Info(model.LogMsg{
			Text: "会话已有进行中的通话，拒绝重复发起",
			Data: map[string]interface{}{"conversationId": convID, "activeRoomId": activeRoomID, "userId": req.UserID},
		})
		return nil, errors.New("当前会话已有进行中的通话")
	}
	// 发起人忙线校验对所有通话类型生效（含群聊），禁止同时参与多场通话。
	busy, _, err := session.UserStatus(l.ctx, l.svcCtx, req.UserID, "")
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, errors.New("您正在通话中")
	}
	targetID := conversation.GetTargetIDByConversation(convID, req.UserID)
	if req.CallType == 1 {
		if _, ok := members[targetID]; !ok || targetID == req.UserID {
			return nil, errors.New("私聊目标无效")
		}
		// 被叫忙线检测：查询失败即拒绝（fail-closed）。
		busy, _, err = session.UserStatus(l.ctx, l.svcCtx, targetID, "")
		if err != nil {
			return nil, err
		}
		if busy {
			return nil, errors.New("对方正在通话中")
		}
	}

	// 2. 生成房间ID（同时作为聊天锚点消息ID）并创建通话会话。
	roomID := uuid.New().String()
	_, err = session.Create(l.ctx, l.svcCtx, session.CreateParams{
		RoomID:         roomID,
		CallerID:       req.UserID,
		TargetID:       targetID,
		CallType:       int32(req.CallType),
		CallMode:       int32(req.CallMode),
		ConversationID: convID,
	})
	if err != nil {
		return nil, err
	}

	// 3. 先落锚点消息再发令牌/振铃：锚点失败则整场取消，避免会话永久停留在「进行中」。
	if err = l.sendInitialCallMessage(req.UserID, convID, roomID, req.CallType, req.CallMode); err != nil {
		_ = session.Finalize(l.ctx, l.svcCtx, roomID, call_models.SessionStatusCanceled)
		return nil, errors.New("发起通话失败，请稍后重试")
	}
	token, err := session.GenerateLiveKitToken(l.svcCtx, req.UserID, roomID)
	if err != nil {
		_ = session.Finalize(l.ctx, l.svcCtx, roomID, call_models.SessionStatusCanceled)
		return nil, err
	}

	// 4. 私聊：推来电振铃并启动超时兜底。
	if req.CallType == 1 {
		go l.sendInviteSignals(req.UserID, targetID, convID, roomID, req.CallType, req.CallMode)
		session.StartRingTimeout(l.svcCtx, roomID)
	}

	l.logger.Info(model.LogMsg{
		Text: "发起通话成功",
		Data: map[string]interface{}{
			"roomId":         roomID,
			"userId":         req.UserID,
			"conversationId": convID,
			"callType":       req.CallType,
			"callMode":       req.CallMode,
		},
	})

	return &types.StartCallRes{
		RoomID:     roomID,
		RoomToken:  token,
		LiveKitUrl: session.LiveKitPublicURL(l.svcCtx),
		MessageID:  roomID,
	}, nil
}

func (l *StartCallLogic) sendInitialCallMessage(callerID, convID, roomID string, callType, callMode int8) error {
	_, err := server.SendMsg(context.Background(), nil, &servertype.SendMsgReq{
		UserID:         callerID,
		ConversationID: convID,
		MessageID:      roomID,
		Msg: &servertype.Msg{
			Type: 9, // 9: 音视频通话
			CallMsg: &servertype.CallMsg{
				RoomID:   roomID,
				CallType: int32(callType),
				CallMode: int32(callMode),
				Status:   1, // 1: 进行中
			},
		},
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "投递通话锚点消息失败",
			Data: map[string]interface{}{"roomId": roomID, "convId": convID, "err": err.Error()},
		})
	}
	return err
}

func (l *StartCallLogic) sendInviteSignals(callerID, targetID, convID, roomID string, callType, callMode int8) {
	callerInfo, _ := server.UserInfo(context.Background(), nil, &servertype.UserInfoReq{UserID: callerID})
	var callerUserInfo map[string]string
	if callerInfo != nil && callerInfo.UserInfo != nil {
		callerUserInfo = map[string]string{
			"userId":   callerID,
			"nickName": callerInfo.UserInfo.NickName,
			"avatar":   callerInfo.UserInfo.Avatar,
		}
	}
	session.SendCallSignal(l.svcCtx, callerID, targetID, roomID, convID, call_models.SignalInvite, map[string]interface{}{
		"callerId":       callerID,
		"callType":       callType,
		"callMode":       callMode,
		"callerUserInfo": callerUserInfo,
		"timestamp":      session.CallTimestamp(),
	})
}
