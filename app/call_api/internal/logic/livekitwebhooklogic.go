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
	beaverlog "github.com/beaver-im/beaver-server-call/utils/beaverlog"
	"github.com/beaver-im/beaver-server-call/utils/beaverlog/model"
	"context"
	"encoding/json"

	"github.com/beaver-im/beaver-server-call/app/call_api/internal/logic/session"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call_api/internal/types"
	"github.com/beaver-im/beaver-server-call/app/call_models"

	"github.com/livekit/protocol/livekit"
)

type LiveKitWebhookLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// LiveKit 服务器回调 (需在网关配置白名单)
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

	roomID := event.Room.Name
	l.logger.Info(model.LogMsg{
		Text: "收到LiveKit回调",
		Data: map[string]interface{}{
			"event":  event.Event,
			"roomId": roomID,
		},
	})

	switch event.Event {
	case "participant_joined":
		if event.Participant != nil {
			if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, event.Room.Name, event.Participant.Identity, int32(call_models.ParticipantStatusJoined)); err != nil {
				l.logger.Error(model.LogMsg{Text: "更新参与者状态(加入)失败", Data: map[string]interface{}{"roomId": roomID, "userId": event.Participant.Identity, "err": err.Error()}})
			}
		}
	case "participant_left":
		if event.Participant != nil {
			// 1. 更新当前人状态为已挂断/离开
			if err = session.UpdateParticipantStatus(l.ctx, l.svcCtx, event.Room.Name, event.Participant.Identity, int32(call_models.ParticipantStatusLeft)); err != nil {
				l.logger.Error(model.LogMsg{Text: "更新参与者状态(离开)失败", Data: map[string]interface{}{"roomId": roomID, "userId": event.Participant.Identity, "err": err.Error()}})
			}

			// 2. 检查房间是否已经没有“加入中”的活跃成员了 (掉线或主动退出)
			if snapshot, pErr := session.Participants(l.ctx, l.svcCtx, roomID); pErr == nil {
				activeCount := 0
				for _, p := range snapshot {
					if p.Status == int32(call_models.ParticipantStatusJoined) {
						activeCount++
					}
				}
				// 3. 如果活跃人数归零，说明大家都离开或掉线了，提前自动结束通话
				if activeCount == 0 {
					l.logger.Info(model.LogMsg{
						Text: "通话房间无活跃成员",
						Data: map[string]interface{}{"roomId": roomID},
					})
					_ = session.Finalize(l.ctx, l.svcCtx, roomID, 0, int32(call_models.SessionStatusEnded))
				}
			}
		}
	case "room_finished":
		var duration int32
		if event.Room != nil {
			duration = int32(event.CreatedAt - event.Room.CreationTime)
		}

		_ = session.Finalize(l.ctx, l.svcCtx, roomID, duration, int32(call_models.SessionStatusEnded))
	}

	return &types.LiveKitWebhookRes{}, nil
}
