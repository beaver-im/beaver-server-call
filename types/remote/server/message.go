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

// A 主体（beaver-server）核心能力 S2S 出入参类型（message 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type AudioFileMsg struct {
	FileUrl  string `json:"fileUrl,omitempty"`
	FileName string `json:"fileName,omitempty"`
	Duration int32  `json:"duration,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

type CallMsg struct {
	RoomID   string `json:"roomId,omitempty"`
	CallType int32  `json:"callType,omitempty"`
	CallMode int32  `json:"callMode,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

type CardMsg struct {
	CardType    int32  `json:"cardType,omitempty"`
	ID          string `json:"id,omitempty"`
	ExpireAt    int64  `json:"expireAt,omitempty"`
	InviteToken string `json:"inviteToken,omitempty"`
}

type CloudDocMsg struct {
	DocID    string `json:"docId,omitempty"`
	DocType  int32  `json:"docType,omitempty"`
	Title    string `json:"title,omitempty"`
	OwnerID  string `json:"ownerId,omitempty"`
	Perm     int32  `json:"perm,omitempty"`
	CoverUrl string `json:"coverUrl,omitempty"`
	Revision int64  `json:"revision,omitempty"`
}

type EmojiMsg struct {
	FileUrl   string `json:"fileUrl,omitempty"`
	EmojiID   string `json:"emojiId,omitempty"`
	PackageID string `json:"packageId,omitempty"`
	Width     int64  `json:"width,omitempty"`
	Height    int64  `json:"height,omitempty"`
}

type FileMsg struct {
	FileUrl   string `json:"fileUrl,omitempty"`
	FileName  string `json:"fileName,omitempty"`
	Size      int64  `json:"size,omitempty"`
	MimeType  string `json:"mimeType,omitempty"`
	Extension string `json:"extension,omitempty"`
	OpenMode  int32  `json:"openMode,omitempty"`
}

type ForwardMsg struct {
	Title    string `json:"title,omitempty"`
	RecordID string `json:"recordId,omitempty"`
	Count    int32  `json:"count,omitempty"`
}

type ImageMsg struct {
	FileUrl string `json:"fileUrl,omitempty"`
	Width   int32  `json:"width,omitempty"`
	Height  int32  `json:"height,omitempty"`
	Size    int64  `json:"size,omitempty"`
}

type InitializeConversationReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	Type           int32    `json:"type,omitempty"`
	UserIDs        []string `json:"userIds,omitempty"`
}

type InitializeConversationRes struct {
	ConversationID string `json:"conversationId,omitempty"`
}

// 查会话成员 ID 列表（message 域 S2S 面，通话权限校验的权威成员真源）。
type GetConversationMemberIDsReq struct {
	ConversationID string `json:"conversationId,omitempty"`
	ExcludeUserID  string `json:"excludeUserId,omitempty"`
}

type GetConversationMemberIDsRes struct {
	UserIDs []string `json:"userIds,omitempty"`
}

type LinkMsg struct {
	Url      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`
	Desc     string `json:"desc,omitempty"`
	ImageUrl string `json:"imageUrl,omitempty"`
}

type MarkdownMsg struct {
	Content string `json:"content,omitempty"`
	Title   string `json:"title,omitempty"`
}

type Msg struct {
	Type            uint32           `json:"type,omitempty"`
	TargetMsgID     string           `json:"targetMsgId,omitempty"`
	TextMsg         *TextMsg         `json:"textMsg,omitempty"`
	ImageMsg        *ImageMsg        `json:"imageMsg,omitempty"`
	VideoMsg        *VideoMsg        `json:"videoMsg,omitempty"`
	FileMsg         *FileMsg         `json:"fileMsg,omitempty"`
	VoiceMsg        *VoiceMsg        `json:"voiceMsg,omitempty"`
	EmojiMsg        *EmojiMsg        `json:"emojiMsg,omitempty"`
	NotificationMsg *NotificationMsg `json:"notificationMsg,omitempty"`
	AudioFileMsg    *AudioFileMsg    `json:"audioFileMsg,omitempty"`
	CallMsg         *CallMsg         `json:"callMsg,omitempty"`
	WithdrawMsg     *WithdrawMsg     `json:"withdrawMsg,omitempty"`
	ForwardMsg      *ForwardMsg      `json:"forwardMsg,omitempty"`
	MarkdownMsg     *MarkdownMsg     `json:"markdownMsg,omitempty"`
	LinkMsg         *LinkMsg         `json:"linkMsg,omitempty"`
	AtUserIDs       []string         `json:"atUserIds,omitempty"`
	CloudDocMsg     *CloudDocMsg     `json:"cloudDocMsg,omitempty"`
	CardMsg         *CardMsg         `json:"cardMsg,omitempty"`
}

type NotificationMsg struct {
	Type   int32    `json:"type,omitempty"`
	Actors []string `json:"actors,omitempty"`
}

type SendMsgReq struct {
	UserID         string `json:"userId,omitempty"`
	ConversationID string `json:"conversationId,omitempty"`
	MessageID      string `json:"messageId,omitempty"`
	Msg            *Msg   `json:"msg,omitempty"`
	DeviceID       string `json:"deviceId,omitempty"`
}

type SendMsgRes struct {
	ID               uint32  `json:"id,omitempty"`
	MessageID        string  `json:"messageId,omitempty"`
	ConversationID   string  `json:"conversationId,omitempty"`
	Msg              *Msg    `json:"msg,omitempty"`
	Sender           *Sender `json:"sender,omitempty"`
	CreatedAt        string  `json:"createdAt,omitempty"`
	MsgPreview       string  `json:"msgPreview,omitempty"`
	Status           uint32  `json:"status,omitempty"`
	Seq              int64   `json:"seq,omitempty"`
	ConversationType uint32  `json:"conversationType,omitempty"`
}

type SendNotificationMessageReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	MessageType    int32    `json:"messageType,omitempty"`
	Content        string   `json:"content,omitempty"`
	RelatedUserID  string   `json:"relatedUserId,omitempty"`
	ReadUserIDs    []string `json:"readUserIds,omitempty"`
}

type SendNotificationMessageRes struct {
	MessageID string `json:"messageId,omitempty"`
}

type Sender struct {
	UserID   string `json:"userId,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	NickName string `json:"nickName,omitempty"`
	UserType int32  `json:"userType,omitempty"`
}

type TextMsg struct {
	Content string `json:"content,omitempty"`
}

type VideoMsg struct {
	FileUrl      string `json:"fileUrl,omitempty"`
	Width        int32  `json:"width,omitempty"`
	Height       int32  `json:"height,omitempty"`
	Duration     int32  `json:"duration,omitempty"`
	ThumbnailUrl string `json:"thumbnailUrl,omitempty"`
	Size         int64  `json:"size,omitempty"`
}

type VoiceMsg struct {
	FileUrl  string `json:"fileUrl,omitempty"`
	Duration int32  `json:"duration,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

type WithdrawMsg struct {
	OriginMsgID string `json:"originMsgId,omitempty"`
}
