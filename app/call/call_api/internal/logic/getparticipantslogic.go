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
)

type GetParticipantsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取房间当前成员列表
func NewGetParticipantsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetParticipantsLogic {
	return &GetParticipantsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_participants", ctx),
	}
}

func (l *GetParticipantsLogic) GetParticipants(req *types.GetCallParticipantsReq) (resp *types.GetCallParticipantsRes, err error) {
	sess, err := session.Load(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		return nil, err
	}
	if err = session.AssertCallParticipant(l.ctx, l.svcCtx, sess, req.UserID); err != nil {
		return nil, err
	}

	rpcResp, err := session.Participants(l.ctx, l.svcCtx, req.RoomID)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询通话参与者列表失败",
			Data: map[string]any{"roomId": req.RoomID, "err": err.Error()},
		})
		return nil, err
	}
	participants := make([]types.Participant, 0, len(rpcResp))
	for _, p := range rpcResp {
		participants = append(participants, types.Participant{UserID: p.UserID, Status: p.Status})
	}
	return &types.GetCallParticipantsRes{Participants: participants}, nil
}
