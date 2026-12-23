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
	"encoding/json"
	"errors"
	"time"

	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"

	"github.com/livekit/protocol/livekit"
)

const (
	// LiveKit 官方 webhook JWT 有效期 5 分钟；事件时间窗口与之对齐，拒绝过期/未来事件重放。
	webhookToleranceSec = 300
	// 幂等键保留 10 分钟，覆盖 LiveKit 回调重试周期。
	webhookDedupTTL = 10 * time.Minute
)

type LiveKitWebhookLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// LiveKit 服务器回调（handler 已用 LiveKit 官方签名校验，网关白名单放行）
func NewLiveKitWebhookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LiveKitWebhookLogic {
	return &LiveKitWebhookLogic{
		ctx:    ctx,
		logger: beaverlog.New("livekit_webhook", ctx),
		svcCtx: svcCtx,
	}
}

func (l *LiveKitWebhookLogic) LiveKitWebhook(req *types.LiveKitWebhookReq) (resp *types.LiveKitWebhookRes, err error) {
	var event livekit.WebhookEvent
	if err := json.Unmarshal(req.Body, &event); err != nil {
		l.logger.Error(model.LogMsg{Text: "解析 Webhook 事件失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, err
	}
	if event.Room == nil {
		return &types.LiveKitWebhookRes{}, nil
	}
	// 时间戳窗口 + Redis 幂等：拒绝重放与重复回调；Redis 异常即 fail-closed，让 LiveKit 重试。
	if event.Id == "" {
		return nil, errors.New("webhook缺少事件ID")
	}
	now := time.Now().Unix()
	if delta := now - event.CreatedAt; delta > webhookToleranceSec || delta < -webhookToleranceSec {
		return nil, errors.New("webhook事件超出有效时间窗口")
	}
	dedupKey := "call:webhook:" + event.Room.Name + ":" + event.Id
	set := l.svcCtx.Redis.SetNX(dedupKey, 1, webhookDedupTTL)
	if err := set.Err(); err != nil {
		l.logger.Error(model.LogMsg{Text: "写入webhook幂等键失败", Data: map[string]interface{}{"eventId": event.Id, "err": err.Error()}})
		return nil, err
	}
	if !set.Val() {
		return &types.LiveKitWebhookRes{}, nil
	}

	roomID := event.Room.Name
	sess, sErr := session.Get(l.ctx, l.svcCtx, roomID)
	if sErr != nil {
		return &types.LiveKitWebhookRes{}, nil
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		// 终态会话的迟到回调直接忽略，避免覆盖终态或产生无意义错误日志。
		return &types.LiveKitWebhookRes{}, nil
	}

	switch event.Event {
	case "participant_joined":
		if event.Participant != nil {
			if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, roomID, event.Participant.Identity, int32(call_models.ParticipantStatusJoined)); err != nil {
				l.logger.Error(model.LogMsg{Text: "更新参与者状态(加入)失败", Data: map[string]interface{}{"roomId": roomID, "userId": event.Participant.Identity, "err": err.Error()}})
			}
		}
	case "participant_left":
		if event.Participant != nil {
			if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, roomID, event.Participant.Identity, int32(call_models.ParticipantStatusLeft)); err != nil {
				l.logger.Error(model.LogMsg{Text: "更新参与者状态(离开)失败", Data: map[string]interface{}{"roomId": roomID, "userId": event.Participant.Identity, "err": err.Error()}})
			}
			// 私聊任一方离开即结束整场，广播取消让另一端及时收起界面。
			if sess.CallType == 1 {
				session.BroadcastCallSignal(l.svcCtx, event.Participant.Identity, sess.ParticipantIDs, roomID, sess.ConversationID,
					call_models.SignalCancel, map[string]interface{}{"callType": sess.CallType, "callMode": sess.CallMode})
			}
			// 房间已无活跃（振铃中/已接听）成员时自然结单；时长由 Finalize 按 start_time 自算。
			session.Reconcile(l.ctx, l.svcCtx, sess)
		}
	case "room_finished":
		_ = session.Finalize(l.ctx, l.svcCtx, roomID, call_models.SessionStatusEnded)
	}

	return &types.LiveKitWebhookRes{}, nil
}
