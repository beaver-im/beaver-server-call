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

package logic

import (
	"context"
	"time"

	mqwsconst "github.com/wsrh8888/beaver-server-call/pkg/common/const/mqwsconst"
	"github.com/wsrh8888/beaver-server-call/pkg/common/wsEnum/wsCommandConst"
	"github.com/wsrh8888/beaver-server-call/pkg/common/wsEnum/wsTypeConst"
	beaverlog "github.com/wsrh8888/beaver-server-call/pkg/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-call/pkg/utils/beaverlog/model"
	"github.com/wsrh8888/beaver-server-call/pkg/utils/conversation"

	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/logic/session"
	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/svc"
	"github.com/wsrh8888/beaver-server-call/app/call_api/internal/types"
	"github.com/wsrh8888/beaver-server-call/app/call_models"
	server "github.com/wsrh8888/beaver-server-call/remote/server"
	servertype "github.com/wsrh8888/beaver-server-call/types/remote/server"

	"github.com/google/uuid"
	"github.com/livekit/protocol/auth"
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
	// 1. 生成房间ID (同时也作为通话记录在聊天中的初始消息ID)
	roomID := uuid.New().String()

	// 2. 解析会话ID获取目标ID (使用工具类统一处理)
	convID := req.ConversationId
	targetID := conversation.GetTargetIDByConversation(convID, req.UserID)

	// 3. 创建通话会话（本域业务，直接落库）
	_, err = session.Create(l.ctx, l.svcCtx, session.CreateParams{
		RoomID:         roomID,
		CallerID:       req.UserID,
		TargetID:       targetID,
		CallType:       int32(req.CallType),
		ConversationID: convID,
	})
	if err != nil {
		return nil, err
	}

	// 4. 生成令牌
	token, err := l.generateToken(req.UserID, roomID)
	if err != nil {
		return nil, err
	}

	// 5. 同步发送第一条“进行中”聊天消息 (作为存证和后期状态补丁的锚点)
	l.sendInitialCallMessage(req.UserID, convID, roomID, roomID, req.CallType)

	// 6. 异步发送 WebSocket 实时弹窗信号 (仅私聊受邀方需要唤起界面；群聊由用户按需进入)
	if req.CallType == 1 {
		go l.sendInviteSignals(req.UserID, targetID, convID, roomID, req.CallType)
		// 开启超时处理定时器
		l.startTimeoutTimer(roomID, targetID)
	}

	l.logger.Info(model.LogMsg{
		Text: "发起通话成功",
		Data: map[string]interface{}{
			"roomId":         roomID,
			"userId":         req.UserID,
			"conversationId": convID,
			"callType":       req.CallType,
		},
	})

	return &types.StartCallRes{
		RoomID:     roomID,
		RoomToken:  token,
		LiveKitUrl: l.svcCtx.Config.LiveKit.Host,
		MessageID:  roomID,
	}, nil
}

// startTimeoutTimer 异步计时器：如果用户在规定时间内未接听，则自动更新状态为超时
func (l *StartCallLogic) startTimeoutTimer(roomID, userID string) {
	time.AfterFunc(30*time.Second, func() {
		ctx := context.Background()
		// 1. 确认用户当前状态
		participants, err := session.Participants(ctx, l.svcCtx, roomID)
		if err != nil {
			return
		}

		isStillCalling := false
		for _, p := range participants {
			if p.UserID == userID && p.Status == 1 { // 1 代表 Calling
				isStillCalling = true
				break
			}
		}

		// 2. 如果依然是待接听状态，则变更为超时
		if isStillCalling {
			_ = session.UpdateParticipantStatus(ctx, l.svcCtx, roomID, userID, 4)
		}
	})
}

func (l *StartCallLogic) generateToken(userID, roomID string) (string, error) {
	at := auth.NewAccessToken(l.svcCtx.Config.LiveKit.ApiKey, l.svcCtx.Config.LiveKit.ApiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     roomID,
	}
	at.AddGrant(grant).SetIdentity(userID).SetValidFor(time.Hour)
	return at.ToJWT()
}

func (l *StartCallLogic) sendInitialCallMessage(callerID, convID, roomID, messageID string, callType int8) {
	// 1. 发送第一条“进行中”记录 (这就是我们的永久锚点)
	_, _ = server.SendMsg(context.Background(), nil, &servertype.SendMsgReq{
		UserId:         callerID,
		ConversationId: convID,
		MessageId:      messageID,
		Msg: &servertype.Msg{
			Type: 9, // 9: 音视频通话
			CallMsg: &servertype.CallMsg{
				RoomId:   roomID,
				CallType: int32(callType),
				Status:   1, // 1: 进行中
			},
		},
	})
}

func (l *StartCallLogic) sendInviteSignals(callerID, targetID, convID, roomID string, callType int8) {
	// 1. 获取发起者基本信息用于被叫方显示
	var callerUserInfo map[string]string
	callerInfo, _ := server.UserInfo(l.ctx, nil, &servertype.UserInfoReq{UserID: callerID})
	if callerInfo != nil && callerInfo.UserInfo != nil {
		callerUserInfo = map[string]string{
			"userId":   callerID,
			"nickName": callerInfo.UserInfo.NickName,
			"avatar":   callerInfo.UserInfo.Avatar,
		}
	}

	// 2. 通过 RocketMQ 异步发送 WebSocket 实时弹窗信号 (纯信令，不入库)
	payload := map[string]interface{}{
		"command":  wsCommandConst.CALL,
		"type":     wsTypeConst.CallReceive,
		"senderId": callerID,
		"targetId": targetID,
		"body": map[string]interface{}{
			"type":           call_models.SignalInvite,
			"roomId":         roomID,
			"callerId":       callerID,
			"callType":       callType,
			"callerUserInfo": callerUserInfo,
			"timestamp":      time.Now().Unix(),
		},
		"conversationId": convID,
	}
	l.svcCtx.RocketMQ.SendMessage(l.ctx, mqwsconst.MqTopicWs, payload)
}
