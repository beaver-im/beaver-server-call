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

// Beaver（RemoteProxy.account / gateway_api）核心能力 S2S 出站调用。
//
// 每个能力一个包级函数：Post 换票 + 带票 POST /api/... 正常业务路由，
// 信封 result 解成 servertype 里手写的 DTO。业务侧直接调本包函数，不经 svc 持有客户端。
package server

import (
	"context"
	"net/http"

	servertype "github.com/beaver-im/beaver-server-call/types/remote/server"
)

func UserListInfo(ctx context.Context, header http.Header, in *servertype.UserListInfoReq) (*servertype.UserListInfoRes, error) {
	return Post[servertype.UserListInfoRes](ctx, "account", "/beaver/api/account/user/v1/list_info", header, in)
}

func InitializeConversation(ctx context.Context, header http.Header, in *servertype.InitializeConversationReq) (*servertype.InitializeConversationRes, error) {
	return Post[servertype.InitializeConversationRes](ctx, "message", "/beaver/api/message/chat/v1/initialize_conversation", header, in)
}

func SendNotificationMessage(ctx context.Context, header http.Header, in *servertype.SendNotificationMessageReq) (*servertype.SendNotificationMessageRes, error) {
	return Post[servertype.SendNotificationMessageRes](ctx, "message", "/beaver/api/message/chat/v1/send_notification_message", header, in)
}

func PushEvent(ctx context.Context, header http.Header, in *servertype.PushEventReq) (*servertype.PushEventRes, error) {
	return Post[servertype.PushEventRes](ctx, "notification", "/beaver/api/notification/push/v1/push_event", header, in)
}

func GetFriendIds(ctx context.Context, header http.Header, in *servertype.GetFriendIdsRequest) (*servertype.GetFriendIdsResponse, error) {
	return Post[servertype.GetFriendIdsResponse](ctx, "relation", "/beaver/api/relation/friend/v1/ids", header, in)
}

// UserInfo A 主体用户信息查询（通话发起人/被邀请人资料展示）。
//
// 走 machine/v1/info 而不是 user/profile/v1/user_info：后者是用户面自助接口，
// UserID 取自网关注入的 Beaver-User-Id 头、且只允许 GET，机器票调用会 405。
func UserInfo(ctx context.Context, header http.Header, in *servertype.UserInfoReq) (*servertype.UserInfoRes, error) {
	return Post[servertype.UserInfoRes](ctx, "account", "/beaver/api/account/user/v1/info", header, in)
}

// SendMsg A 主体消息发送（通话挂断后往会话投递通话消息）。
func SendMsg(ctx context.Context, header http.Header, in *servertype.SendMsgReq) (*servertype.SendMsgRes, error) {
	return Post[servertype.SendMsgRes](ctx, "message", "/beaver/api/message/chat/v1/send", header, in)
}

// GetConversationMemberIDs 查会话成员 ID 列表：通话所有入场的身份与会话成员校验以此为准。
func GetConversationMemberIDs(ctx context.Context, header http.Header, in *servertype.GetConversationMemberIDsReq) (*servertype.GetConversationMemberIDsRes, error) {
	return Post[servertype.GetConversationMemberIDsRes](ctx, "message", "/beaver/api/message/chat/v1/conversation_members", header, in)
}
