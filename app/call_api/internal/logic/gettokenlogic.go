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

package logic

import (
	"context"
	"errors"
	"time"

	mqwsconst "github.com/beaver-im/beaver-server-call/common/const/mqwsconst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsCommandConst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsTypeConst"
	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call_models"

	"github.com/livekit/protocol/auth"
)

type GetTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 接听通话并获取令牌
func NewGetTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTokenLogic {
	return &GetTokenLogic{
		ctx:    ctx,
		logger: beaverlog.New("get_token", ctx),
		svcCtx: svcCtx,
	}
}

func (l *GetTokenLogic) GetToken(req *types.GetCallTokenReq) (resp *types.GetCallTokenRes, err error) {
	// 1. 校验会话和参与者身份
	sess, err := session.Get(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, errors.New("通话会话不存在")
	}

	isParticipant := false
	for _, pid := range sess.ParticipantIDs {
		if pid == req.UserID {
			isParticipant = true
			break
		}
	}

	// 核心逻辑：如果是群聊 (Type 2)，允许群内其他成员主动加入，
	// 即便他们不在初始参与者名单（ParticipantIDs）中。
	if !isParticipant && sess.CallType == 2 {
		isParticipant = true
	}

	if !isParticipant {
		return nil, errors.New("无权进入该通话")
	}

	// 2. 更新状态为已接听
	if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, 2); err != nil {
		return nil, err
	}

	// 3. 生成令牌
	token, err := l.generateToken(req.UserID, req.RoomID)
	if err != nil {
		return nil, err
	}

	// 4. [核心修复] 发送信令告知所有参与者有人接听 (同步多端状态并更新其他人的成员列表)
	for _, pid := range sess.ParticipantIDs {
		go l.sendAcceptSignal(req.UserID, pid, req.RoomID, sess.ConversationID)
	}

	// 5. 获取全量成员列表快照 (包含呼叫中、已加入、已拒绝等)
	participants := make([]types.Participant, 0)
	if snapshot, pErr := session.Participants(l.ctx, l.svcCtx, req.RoomID); pErr == nil {
		for _, p := range snapshot {
			participants = append(participants, types.Participant{
				UserID: p.UserID,
				Status: p.Status,
			})
		}
	}

	l.logger.Info(model.LogMsg{
		Text: "接听通话成功",
		Data: map[string]interface{}{
			"userId": req.UserID,
			"roomId": req.RoomID,
		},
	})
	return &types.GetCallTokenRes{
		RoomToken:    token,
		LiveKitUrl:   l.svcCtx.Config.LiveKit.Host,
		Participants: participants,
	}, nil
}

func (l *GetTokenLogic) generateToken(userID, roomID string) (string, error) {
	at := auth.NewAccessToken(l.svcCtx.Config.LiveKit.ApiKey, l.svcCtx.Config.LiveKit.ApiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     roomID,
	}
	at.AddGrant(grant).SetIdentity(userID).SetValidFor(time.Hour)
	return at.ToJWT()
}

func (l *GetTokenLogic) sendAcceptSignal(acceptorID, callerID, roomID, convID string) {
	payload := map[string]interface{}{
		"command":  wsCommandConst.CALL,
		"type":     wsTypeConst.CallReceive,
		"senderId": acceptorID,
		"targetId": callerID,
		"body": map[string]interface{}{
			"type":   call_models.SignalAccept,
			"userId": acceptorID,
			"roomId": roomID,
		},
		"conversationId": convID,
	}
	l.svcCtx.RocketMQ.SendMessage(l.ctx, mqwsconst.TopicRealtimeSync, payload)
}
