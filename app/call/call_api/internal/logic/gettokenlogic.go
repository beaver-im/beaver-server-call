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

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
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
	sess, err := session.Load(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		return nil, errors.New("通话已结束")
	}
	// 身份校验：私聊/群聊都必须先是会话成员；不再对群聊无条件放行。
	if err = session.AssertConversationMember(l.ctx, l.svcCtx, sess, req.UserID); err != nil {
		return nil, err
	}

	st, err := session.State(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	cur, exists := st.ByUser[req.UserID]
	if sess.CallType == 1 {
		if !exists {
			return nil, errors.New("非本通话参与者")
		}
		if cur >= call_models.ParticipantStatusRejected {
			return nil, errors.New("通话已拒绝或超时，无法再接听")
		}
	} else if cur != call_models.ParticipantStatusJoined {
		// 群聊中途加入受人数上限约束。
		if st.Joined >= l.svcCtx.Config.Call.MaxParticipants {
			return nil, errors.New("通话人数已达上限")
		}
	}

	// 更新状态为已接听；已有 Joined 记录时幂等。
	if cur != call_models.ParticipantStatusJoined {
		if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, int32(call_models.ParticipantStatusJoined)); err != nil {
			return nil, err
		}
	}

	token, err := session.GenerateLiveKitToken(l.svcCtx, req.UserID, req.RoomID)
	if err != nil {
		return nil, err
	}

	// 通知所有参与者有人接听（含本用户的其他设备），同步成员列表。
	session.BroadcastCallSignal(l.svcCtx, req.UserID, sess.ParticipantIDs, req.RoomID, sess.ConversationID,
		call_models.SignalAccept, map[string]interface{}{
			"callMode": sess.CallMode,
			"callType": sess.CallType,
		})

	participants := make([]types.Participant, 0)
	if snapshot, pErr := session.Participants(l.ctx, l.svcCtx, req.RoomID); pErr == nil {
		for _, p := range snapshot {
			participants = append(participants, types.Participant{UserID: p.UserID, Status: p.Status})
		}
	}

	l.logger.Info(model.LogMsg{
		Text: "接听通话成功",
		Data: map[string]interface{}{"userId": req.UserID, "roomId": req.RoomID},
	})
	return &types.GetCallTokenRes{
		RoomToken:    token,
		LiveKitUrl:   session.LiveKitPublicURL(l.svcCtx),
		Participants: participants,
	}, nil
}
