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

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
)

type HangupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 主动挂断或拒绝通话
func NewHangupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HangupLogic {
	return &HangupLogic{
		ctx:    ctx,
		logger: beaverlog.New("hangup_call", ctx),
		svcCtx: svcCtx,
	}
}

func (l *HangupLogic) Hangup(req *types.HangupCallReq) (resp *types.HangupCallRes, err error) {
	sess, err := session.Load(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		return &types.HangupCallRes{}, nil // 终态幂等
	}
	if err = session.AssertCallParticipant(l.ctx, l.svcCtx, sess, req.UserID); err != nil {
		return nil, err
	}

	st, err := session.State(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	cur := st.ByUser[req.UserID]

	switch {
	case cur == call_models.ParticipantStatusCalling:
		// 振铃中挂断 = 拒绝接听
		if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, int32(call_models.ParticipantStatusRejected)); err != nil {
			return nil, err
		}
		session.BroadcastCallSignal(l.svcCtx, req.UserID, sess.ParticipantIDs, req.RoomID, sess.ConversationID,
			call_models.SignalReject, map[string]interface{}{"callType": sess.CallType, "callMode": sess.CallMode})
		// 私聊未接通且被叫拒绝/超时 → 整场拒接结单；群聊只要有主叫在通话中，其他受邀者拒绝不结束整场。
		if !sess.Started && sess.CallType == 1 {
			if after, sErr := session.State(l.ctx, l.svcCtx, req.RoomID); sErr == nil {
				allDeclined := true
				for uid, ps := range after.ByUser {
					if uid != sess.CallerID && (ps == call_models.ParticipantStatusCalling || ps == call_models.ParticipantStatusJoined) {
						allDeclined = false
						break
					}
				}
				if allDeclined {
					_ = session.Finalize(l.ctx, l.svcCtx, req.RoomID, call_models.SessionStatusRejected)
				}
			}
		}

	case cur == call_models.ParticipantStatusJoined && req.UserID == sess.CallerID && !sess.Started:
		// 主叫在无人接听前挂断 = 取消呼叫，被叫停止振铃。
		_ = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, int32(call_models.ParticipantStatusLeft))
		session.BroadcastCallSignal(l.svcCtx, req.UserID, sess.ParticipantIDs, req.RoomID, sess.ConversationID,
			call_models.SignalCancel, map[string]interface{}{"callType": sess.CallType, "callMode": sess.CallMode})
		_ = session.Finalize(l.ctx, l.svcCtx, req.RoomID, call_models.SessionStatusCanceled)

	case cur == call_models.ParticipantStatusJoined:
		// 已接通后挂断：私聊结束整场；群聊只退出自己，无人剩余时才结单。
		if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, int32(call_models.ParticipantStatusLeft)); err != nil {
			return nil, err
		}
		session.BroadcastCallSignal(l.svcCtx, req.UserID, sess.ParticipantIDs, req.RoomID, sess.ConversationID,
			call_models.SignalHangup, map[string]interface{}{"callType": sess.CallType, "callMode": sess.CallMode})
		if sess.CallType == 1 {
			_ = session.Finalize(l.ctx, l.svcCtx, req.RoomID, call_models.SessionStatusEnded)
		} else {
			session.Reconcile(l.ctx, l.svcCtx, sess)
		}

	default:
		// 已拒绝/超时/离开：幂等返回成功。
		return &types.HangupCallRes{}, nil
	}

	l.logger.Info(model.LogMsg{
		Text: "通话挂断成功",
		Data: map[string]interface{}{"roomId": req.RoomID, "userId": req.UserID, "status": cur},
	})
	return &types.HangupCallRes{}, nil
}
