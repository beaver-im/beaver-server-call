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

	mqwsconst "github.com/beaver-im/beaver-server-call/common/const/mqwsconst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsCommandConst"
	"github.com/beaver-im/beaver-server-call/common/wsEnum/wsTypeConst"
	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call_models"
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
	// 1. 获取会话信息
	sess, err := session.Get(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, errors.New("通话会话不存在")
	}

	// 2. 根据通话类型决定状态和信令
	status := int32(5) // 默认挂断 (Left)
	signalType := call_models.SignalHangup

	if sess.CallType == 2 {
		// 群聊：统一视为拒绝/退出，不结束会话
		status = 3 // 拒绝 (Rejected)
		signalType = call_models.SignalReject
	}

	// 3. 更新当前参与者状态
	_ = session.UpdateParticipantStatus(l.ctx, l.svcCtx, req.RoomID, req.UserID, status)

	// 4. 判断是否需要结束整个会话 (私聊或发起者主动挂断)
	if sess.CallType == 1 || req.UserID == sess.CallerID {
		_ = session.Finalize(l.ctx, l.svcCtx, req.RoomID, 0, 3)
	}

	// 5. [核心修复] 发送信令告知所有人 (包括自己的其他设备同步)
	for _, pid := range sess.ParticipantIDs {
		go l.sendSignal(req.UserID, pid, req.RoomID, sess.ConversationID, signalType)
	}

	l.logger.Info(model.LogMsg{
		Text: "通话挂断成功",
		Data: map[string]interface{}{
			"roomId": req.RoomID,
			"userId": req.UserID,
			"status": status,
		},
	})

	return &types.HangupCallRes{}, nil
}

func (l *HangupLogic) sendSignal(hanguperID, targetID, roomID, convID, signalType string) {
	payload := map[string]interface{}{
		"command":  wsCommandConst.CALL,
		"type":     wsTypeConst.CallReceive,
		"senderId": hanguperID,
		"targetId": targetID,
		"body": map[string]interface{}{
			"type":   signalType,
			"userId": hanguperID,
			"roomId": roomID,
		},
		"conversationId": convID,
	}
	l.svcCtx.RocketMQ.SendMessage(l.ctx, mqwsconst.TopicRealtimeSync, payload)
}
