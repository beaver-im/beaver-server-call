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
	server "github.com/beaver-im/beaver-server-call/remote/server"
	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"
)

type InviteMemberLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 群聊中邀请成员入场
func NewInviteMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InviteMemberLogic {
	return &InviteMemberLogic{
		ctx:    ctx,
		logger: beaverlog.New("invite_member", ctx),
		svcCtx: svcCtx,
	}
}

func (l *InviteMemberLogic) InviteMember(req *types.InviteCallMemberReq) (resp *types.InviteCallMemberRes, err error) {
	sess, err := session.Load(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		return nil, errors.New("通话已结束")
	}
	if sess.CallType != 2 {
		return nil, errors.New("仅群聊通话支持邀请成员")
	}
	// 邀请者必须在通话中，受邀者必须都在本会话成员名单内。
	if err = session.AssertCallParticipant(l.ctx, l.svcCtx, sess, req.UserID); err != nil {
		return nil, err
	}
	st, err := session.State(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if st.ByUser[req.UserID] != call_models.ParticipantStatusJoined {
		return nil, errors.New("仅通话中成员可邀请他人")
	}
	targets, err := session.AssertTargetsInConversation(l.ctx, l.svcCtx, sess, req.UserID, req.TargetIds)
	if err != nil {
		return nil, err
	}

	callerInfo, _ := server.UserInfo(l.ctx, nil, &servertype.UserInfoReq{UserID: req.UserID})
	var callerUserInfo map[string]string
	if callerInfo != nil && callerInfo.UserInfo != nil {
		callerUserInfo = map[string]string{
			"userId":   req.UserID,
			"nickName": callerInfo.UserInfo.NickName,
			"avatar":   callerInfo.UserInfo.Avatar,
		}
	}

	invited := make([]string, 0, len(targets))
	for _, targetID := range targets {
		// 忙线过滤（排除本通话），避免对正在另一场通话的人反复振铃；查询失败即拒绝（fail-closed）。
		busy, _, uErr := session.UserStatus(l.ctx, l.svcCtx, targetID, sess.RoomID)
		if uErr != nil {
			return nil, uErr
		}
		if busy {
			continue
		}
		if st.Calling+st.Joined+len(invited) >= l.svcCtx.Config.Call.MaxParticipants {
			break
		}
		if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, targetID, int32(call_models.ParticipantStatusCalling)); err != nil {
			continue
		}
		invited = append(invited, targetID)

		session.SendCallSignal(l.svcCtx, req.UserID, targetID, req.RoomID, sess.ConversationID,
			call_models.SignalInvite, map[string]interface{}{
				"callerId":       req.UserID,
				"callType":       sess.CallType,
				"callMode":       sess.CallMode,
				"callerUserInfo": callerUserInfo,
				"timestamp":      session.CallTimestamp(),
			})
		// 通知房间内其他已入会成员：该成员正在被呼叫（不触发来电弹窗）。
		others := make([]string, 0, len(sess.ParticipantIDs))
		for _, pid := range sess.ParticipantIDs {
			if pid != targetID {
				others = append(others, pid)
			}
		}
		session.BroadcastCallSignal(l.svcCtx, req.UserID, others, req.RoomID, sess.ConversationID,
			call_models.SignalMemberInvited, map[string]interface{}{
				"userId":   targetID,
				"status":   int32(call_models.ParticipantStatusCalling),
				"callType": sess.CallType,
				"callMode": sess.CallMode,
			})
	}
	if len(invited) > 0 {
		session.StartRingTimeout(l.svcCtx, req.RoomID)
	}

	l.logger.Info(model.LogMsg{
		Text: "邀请通话成员成功",
		Data: map[string]interface{}{
			"roomId":    req.RoomID,
			"inviterId": req.UserID,
			"targetIds": invited,
		},
	})
	return &types.InviteCallMemberRes{}, nil
}
