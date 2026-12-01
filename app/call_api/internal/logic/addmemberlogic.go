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

type AddMemberLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 群聊中途加入通话
func NewAddMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddMemberLogic {
	return &AddMemberLogic{
		ctx:    ctx,
		logger: beaverlog.New("add_member", ctx),
		svcCtx: svcCtx,
	}
}

func (l *AddMemberLogic) AddMember(req *types.AddCallMemberReq) (resp *types.AddCallMemberRes, err error) {
	// 1. 校验会话
	sess, err := session.Get(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, errors.New("通话会话不存在")
	}

	// 2. 更新/加入状态为已接听 (joined)
	if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, 2); err != nil {
		return nil, err
	}

	// [核心修复] 给所有人发送接听信令 (包括自己的其他设备同步)
	for _, pid := range sess.ParticipantIDs {
		go l.sendAcceptSignal(req.UserID, pid, req.RoomID, sess.ConversationID)
	}

	// 3. 生成令牌
	at := auth.NewAccessToken(l.svcCtx.Config.LiveKit.ApiKey, l.svcCtx.Config.LiveKit.ApiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     req.RoomID,
	}
	at.AddGrant(grant).SetIdentity(req.UserID).SetValidFor(time.Hour)
	token, err := at.ToJWT()
	if err != nil {
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "加入通话成功",
		Data: map[string]interface{}{
			"userId": req.UserID,
			"roomId": req.RoomID,
		},
	})
	return &types.AddCallMemberRes{
		RoomToken:  token,
		LiveKitUrl: l.svcCtx.Config.LiveKit.Host,
	}, nil
}

func (l *AddMemberLogic) sendAcceptSignal(acceptorID, targetID, roomID, convID string) {
	payload := map[string]interface{}{
		"command":  wsCommandConst.CALL,
		"type":     wsTypeConst.CallReceive,
		"senderId": acceptorID,
		"targetId": targetID,
		"body": map[string]interface{}{
			"type":   call_models.SignalAccept,
			"userId": acceptorID,
			"roomId": roomID,
		},
		"conversationId": convID,
	}
	l.svcCtx.RocketMQ.SendMessage(l.ctx, mqwsconst.TopicRealtimeSync, payload)
}
