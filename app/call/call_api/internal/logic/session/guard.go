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

package session

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_models"
	server "github.com/beaver-im/beaver-server-call/remote/server"
	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"
)

const (
	convMemberCacheKeyPrefix = "call:conv_members:"
	convMemberCacheTTL       = 10 * time.Second
)

// Load 读取通话会话，并对振铃超时做幂等兜底结单。
// 延迟队列是主驱动；任意请求读路径仍提供兜底，避免队列短暂不可用时会话悬挂。
func Load(ctx context.Context, svcCtx *svc.ServiceContext, roomID string) (*Session, error) {
	sess, err := Get(ctx, svcCtx, roomID)
	if err != nil {
		return nil, errors.New("通话会话不存在")
	}
	if call_models.IsTerminal(call_models.SessionStatus(sess.Status)) {
		return sess, nil
	}

	timedOut, err := ExpireRinging(ctx, svcCtx, roomID, svcCtx.Config.Call.RingTimeoutSec)
	if err != nil {
		return nil, err
	}
	if len(timedOut) > 0 {
		notifyTimeout(ctx, svcCtx, sess, timedOut)
		Reconcile(ctx, svcCtx, sess)
		ScheduleNextRingTimeout(ctx, svcCtx, roomID)
		// 超时可能已触发 Finalize，返回最新会话，避免调用方拿着调用中状态继续接听/发令牌。
		if fresh, freshErr := Get(ctx, svcCtx, roomID); freshErr == nil {
			sess = fresh
		}
	}
	return sess, nil
}

// notifyTimeout 按会话类型分发振铃超时事件：
// 私聊：整场未接听，广播 CANCEL 让双方收起界面，随后 Reconcile 结单为未接听。
// 群聊：只通知超时者本人收起来电窗，以及已接听成员更新该成员状态，不关闭整场通话。
func notifyTimeout(ctx context.Context, svcCtx *svc.ServiceContext, sess *Session, timedOut []string) {
	if sess.CallType == 1 {
		BroadcastCallSignal(svcCtx, "", sess.ParticipantIDs, sess.RoomID, sess.ConversationID,
			call_models.SignalCancel, map[string]interface{}{"callType": sess.CallType})
		return
	}
	st, err := State(ctx, svcCtx, sess.RoomID)
	if err != nil {
		return
	}
	joined := make([]string, 0)
	for uid, ps := range st.ByUser {
		if ps == call_models.ParticipantStatusJoined {
			joined = append(joined, uid)
		}
	}
	for _, timedOutID := range timedOut {
		extra := map[string]interface{}{
			"userId":   timedOutID,
			"status":   int32(call_models.ParticipantStatusTimeout),
			"callType": sess.CallType,
			"callMode": sess.CallMode,
		}
		SendCallSignal(svcCtx, "", timedOutID, sess.RoomID, sess.ConversationID, call_models.SignalTimeout, extra)
		for _, uid := range joined {
			if uid == timedOutID {
				continue
			}
			SendCallSignal(svcCtx, "", uid, sess.RoomID, sess.ConversationID, call_models.SignalTimeout, extra)
		}
	}
}

// Reconcile 在会话已不可能继续时结束会话。
// 私聊：被叫未接/拒绝/离开或主叫离开即结束，不能因为主叫始终是 joined 而漏结单。
// 群聊：只要仍有振铃中/已接听成员就继续；全部退出后正常结束，从未接通记未接听。
func Reconcile(ctx context.Context, svcCtx *svc.ServiceContext, sess *Session) {
	st, err := State(ctx, svcCtx, sess.RoomID)
	if err != nil {
		return
	}
	if sess.CallType == 1 {
		callerStatus := st.ByUser[sess.CallerID]
		if sess.Started {
			_ = Finalize(ctx, svcCtx, sess.RoomID, call_models.SessionStatusEnded)
			return
		}
		// 未接通阶段：主叫仍在等待且被叫仍振铃时继续等待。
		if st.Calling > 0 && callerStatus == call_models.ParticipantStatusJoined {
			return
		}
		status := call_models.SessionStatusMissed
		if callerStatus != call_models.ParticipantStatusJoined {
			status = call_models.SessionStatusCanceled
		} else {
			for uid, ps := range st.ByUser {
				if uid != sess.CallerID && ps == call_models.ParticipantStatusRejected {
					status = call_models.SessionStatusRejected
					break
				}
			}
		}
		_ = Finalize(ctx, svcCtx, sess.RoomID, status)
		return
	}
	if st.Calling > 0 || st.Joined > 0 {
		return
	}
	status := call_models.SessionStatusEnded
	if !sess.Started {
		status = call_models.SessionStatusMissed
	}
	_ = Finalize(ctx, svcCtx, sess.RoomID, status)
}

// ConversationMemberSet 取会话成员集合：10 秒 Redis 短缓存，未命中走 message 域 S2S；
// S2S 失败即拒绝（fail-closed），不使用过期缓存兜底。
func ConversationMemberSet(ctx context.Context, svcCtx *svc.ServiceContext, convID string) (map[string]struct{}, error) {
	key := convMemberCacheKeyPrefix + convID
	if raw, err := svcCtx.Redis.Get(key).Bytes(); err == nil {
		var ids []string
		if json.Unmarshal(raw, &ids) == nil {
			set := make(map[string]struct{}, len(ids))
			for _, uid := range ids {
				set[uid] = struct{}{}
			}
			return set, nil
		}
	}

	res, err := server.GetConversationMemberIDs(ctx, nil, &servertype.GetConversationMemberIDsReq{ConversationID: convID})
	if err != nil || res == nil {
		return nil, errors.New("查询会话成员失败")
	}
	if raw, err := json.Marshal(res.UserIDs); err == nil {
		_ = svcCtx.Redis.Set(key, raw, convMemberCacheTTL).Err()
	}
	set := make(map[string]struct{}, len(res.UserIDs))
	for _, uid := range res.UserIDs {
		set[uid] = struct{}{}
	}
	return set, nil
}

// AssertConversationMember 校验用户在会话成员名单内。
func AssertConversationMember(ctx context.Context, svcCtx *svc.ServiceContext, sess *Session, userID string) error {
	set, err := ConversationMemberSet(ctx, svcCtx, sess.ConversationID)
	if err != nil {
		return err
	}
	if _, ok := set[userID]; !ok {
		return errors.New("无权访问该会话的通话")
	}
	return nil
}

// AssertCallParticipant 校验用户既是会话成员，也是本通话参与者。
func AssertCallParticipant(ctx context.Context, svcCtx *svc.ServiceContext, sess *Session, userID string) error {
	if err := AssertConversationMember(ctx, svcCtx, sess, userID); err != nil {
		return err
	}
	for _, pid := range sess.ParticipantIDs {
		if pid == userID {
			return nil
		}
	}
	return errors.New("非本通话参与者")
}

// AssertTargetsInConversation 校验批量目标全部属于会话成员，并去重（剔除发起者自身）。
func AssertTargetsInConversation(ctx context.Context, svcCtx *svc.ServiceContext, sess *Session, inviterID string, targets []string) ([]string, error) {
	set, err := ConversationMemberSet(ctx, svcCtx, sess.ConversationID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(targets))
	seen := map[string]struct{}{inviterID: {}}
	for _, uid := range targets {
		if uid == "" {
			continue
		}
		if _, ok := set[uid]; !ok {
			return nil, errors.New("受邀人不是会话成员")
		}
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		out = append(out, uid)
	}
	if len(out) == 0 {
		return nil, errors.New("受邀人不能为空")
	}
	return out, nil
}
