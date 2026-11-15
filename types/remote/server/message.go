/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

// A 主体（beaver-server）核心能力 S2S 出入参类型（message 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type AudioFileMsg struct {
	FileUrl  string `json:"file_url,omitempty"`
	FileName string `json:"file_name,omitempty"`
	Duration int32  `json:"duration,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

type CallMsg struct {
	RoomId   string `json:"room_id,omitempty"`
	CallType int32  `json:"call_type,omitempty"`
	Status   int32  `json:"status,omitempty"`
	Duration int64  `json:"duration,omitempty"`
}

type CardMsg struct {
	CardType    int32  `json:"card_type,omitempty"`
	Id          string `json:"id,omitempty"`
	ExpireAt    int64  `json:"expire_at,omitempty"`
	InviteToken string `json:"invite_token,omitempty"`
}

type CloudDocMsg struct {
	DocId    string `json:"doc_id,omitempty"`
	DocType  int32  `json:"doc_type,omitempty"`
	Title    string `json:"title,omitempty"`
	OwnerId  string `json:"owner_id,omitempty"`
	Perm     int32  `json:"perm,omitempty"`
	CoverUrl string `json:"cover_url,omitempty"`
	Revision int64  `json:"revision,omitempty"`
}

type EmojiMsg struct {
	FileUrl   string `json:"file_url,omitempty"`
	EmojiId   string `json:"emoji_id,omitempty"`
	PackageId string `json:"package_id,omitempty"`
	Width     int64  `json:"width,omitempty"`
	Height    int64  `json:"height,omitempty"`
}

type FileMsg struct {
	FileUrl   string `json:"file_url,omitempty"`
	FileName  string `json:"file_name,omitempty"`
	Size      int64  `json:"size,omitempty"`
	MimeType  string `json:"mime_type,omitempty"`
	Extension string `json:"extension,omitempty"`
	OpenMode  int32  `json:"open_mode,omitempty"`
}

type ForwardMsg struct {
	Title    string `json:"title,omitempty"`
	RecordId string `json:"record_id,omitempty"`
	Count    int32  `json:"count,omitempty"`
}

type ImageMsg struct {
	FileUrl string `json:"file_url,omitempty"`
	Width   int32  `json:"width,omitempty"`
	Height  int32  `json:"height,omitempty"`
	Size    int64  `json:"size,omitempty"`
}

type InitializeConversationReq struct {
	ConversationId string   `json:"conversation_id,omitempty"`
	Type           int32    `json:"type,omitempty"`
	UserIds        []string `json:"user_ids,omitempty"`
}

type InitializeConversationRes struct {
	ConversationId string `json:"conversation_id,omitempty"`
}

type LinkMsg struct {
	Url      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`
	Desc     string `json:"desc,omitempty"`
	ImageUrl string `json:"image_url,omitempty"`
}

type MarkdownMsg struct {
	Content string `json:"content,omitempty"`
	Title   string `json:"title,omitempty"`
}

type Msg struct {
	Type            uint32           `json:"type,omitempty"`
	TargetMsgId     string           `json:"target_msg_id,omitempty"`
	TextMsg         *TextMsg         `json:"text_msg,omitempty"`
	ImageMsg        *ImageMsg        `json:"image_msg,omitempty"`
	VideoMsg        *VideoMsg        `json:"video_msg,omitempty"`
	FileMsg         *FileMsg         `json:"file_msg,omitempty"`
	VoiceMsg        *VoiceMsg        `json:"voice_msg,omitempty"`
	EmojiMsg        *EmojiMsg        `json:"emoji_msg,omitempty"`
	NotificationMsg *NotificationMsg `json:"notification_msg,omitempty"`
	AudioFileMsg    *AudioFileMsg    `json:"audio_file_msg,omitempty"`
	CallMsg         *CallMsg         `json:"call_msg,omitempty"`
	WithdrawMsg     *WithdrawMsg     `json:"withdraw_msg,omitempty"`
	ReplyMsg        *ReplyMsg        `json:"reply_msg,omitempty"`
	ForwardMsg      *ForwardMsg      `json:"forward_msg,omitempty"`
	MarkdownMsg     *MarkdownMsg     `json:"markdown_msg,omitempty"`
	LinkMsg         *LinkMsg         `json:"link_msg,omitempty"`
	AtUserIds       []string         `json:"at_user_ids,omitempty"`
	CloudDocMsg     *CloudDocMsg     `json:"cloud_doc_msg,omitempty"`
	CardMsg         *CardMsg         `json:"card_msg,omitempty"`
}

type NotificationMsg struct {
	Type   int32    `json:"type,omitempty"`
	Actors []string `json:"actors,omitempty"`
}

type ReplyMsg struct {
	OriginMsgId string `json:"origin_msg_id,omitempty"`
	OriginMsg   *Msg   `json:"origin_msg,omitempty"`
	ReplyMsg    *Msg   `json:"reply_msg,omitempty"`
}

type SendMsgReq struct {
	UserId         string `json:"user_id,omitempty"`
	ConversationId string `json:"conversation_id,omitempty"`
	MessageId      string `json:"message_id,omitempty"`
	Msg            *Msg   `json:"msg,omitempty"`
	DeviceId       string `json:"device_id,omitempty"`
}

type SendMsgRes struct {
	Id               uint32  `json:"id,omitempty"`
	MessageId        string  `json:"message_id,omitempty"`
	ConversationId   string  `json:"conversation_id,omitempty"`
	Msg              *Msg    `json:"msg,omitempty"`
	Sender           *Sender `json:"sender,omitempty"`
	CreatedAt        string  `json:"created_at,omitempty"`
	MsgPreview       string  `json:"msg_preview,omitempty"`
	Status           uint32  `json:"status,omitempty"`
	Seq              int64   `json:"seq,omitempty"`
	ConversationType uint32  `json:"conversation_type,omitempty"`
}

type SendNotificationMessageReq struct {
	ConversationId string   `json:"conversation_id,omitempty"`
	MessageType    int32    `json:"message_type,omitempty"`
	Content        string   `json:"content,omitempty"`
	RelatedUserId  string   `json:"related_user_id,omitempty"`
	ReadUserIds    []string `json:"read_user_ids,omitempty"`
}

type SendNotificationMessageRes struct {
	MessageId string `json:"message_id,omitempty"`
}

type Sender struct {
	UserId   string `json:"user_id,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	NickName string `json:"nick_name,omitempty"`
	UserType int32  `json:"user_type,omitempty"`
}

type TextMsg struct {
	Content string `json:"content,omitempty"`
}

type VideoMsg struct {
	FileUrl      string `json:"file_url,omitempty"`
	Width        int32  `json:"width,omitempty"`
	Height       int32  `json:"height,omitempty"`
	Duration     int32  `json:"duration,omitempty"`
	ThumbnailUrl string `json:"thumbnail_url,omitempty"`
	Size         int64  `json:"size,omitempty"`
}

type VoiceMsg struct {
	FileUrl  string `json:"file_url,omitempty"`
	Duration int32  `json:"duration,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

type WithdrawMsg struct {
	OriginMsgId string `json:"origin_msg_id,omitempty"`
	OriginMsg   *Msg   `json:"origin_msg,omitempty"`
}
