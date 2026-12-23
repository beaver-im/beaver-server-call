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
	sess, err := session.Load(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		return nil, errors.New("通话已结束")
	}
	if sess.CallType != 2 {
		return nil, errors.New("私聊通话不支持中途加入")
	}
	if err = session.AssertConversationMember(l.ctx, l.svcCtx, sess, req.UserID); err != nil {
		return nil, err
	}

	st, err := session.State(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if st.ByUser[req.UserID] != call_models.ParticipantStatusJoined {
		if st.Joined >= l.svcCtx.Config.Call.MaxParticipants {
			return nil, errors.New("通话人数已达上限")
		}
		if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, int32(call_models.ParticipantStatusJoined)); err != nil {
			return nil, err
		}
		session.BroadcastCallSignal(l.svcCtx, req.UserID, sess.ParticipantIDs, req.RoomID, sess.ConversationID,
			call_models.SignalAccept, map[string]interface{}{
				"callMode": sess.CallMode,
				"callType": sess.CallType,
			})
	}

	token, err := session.GenerateLiveKitToken(l.svcCtx, req.UserID, req.RoomID)
	if err != nil {
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "加入通话成功",
		Data: map[string]interface{}{"userId": req.UserID, "roomId": req.RoomID},
	})
	return &types.AddCallMemberRes{
		RoomToken:  token,
		LiveKitUrl: session.LiveKitPublicURL(l.svcCtx),
	}, nil
}
