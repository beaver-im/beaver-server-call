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

package call_models

import (
	"github.com/beaver-im/beaver-server-call/common/models"
	"time"
)

/*
SessionStatus 业务逻辑说明：
1. 待接听/进行中 (1): A发起呼叫时默认为1；只要有1人在振铃或通话中，状态始终为1。
3. 已结束 (3): 通话正常进行后，所有人均已退出房间。
4. 未接听 (4): 呼叫发出后无人接听（全部超时），或主叫在接通前取消。
5. 拒接 (5): 所有受邀者均明确拒绝。
6. 已取消 (6): 主叫在对方接听前主动取消呼叫。

终态与聊天锚点消息 CallMsg.Status 固定映射：status - 1（3→2 已结束，4→3 未接听，5→4 已拒绝，6→5 已取消）。
*/

// SessionStatus 会话状态
type SessionStatus int8

const (
	SessionStatusCalling  SessionStatus = 1 // 待接听/进行中
	SessionStatusEnded    SessionStatus = 3 // 已结束
	SessionStatusMissed   SessionStatus = 4 // 未接听 (全部超时)
	SessionStatusRejected SessionStatus = 5 // 拒接 (全部拒绝)
	SessionStatusCanceled SessionStatus = 6 // 主叫取消

	// CallStatusEnded 等聊天锚点消息状态与主仓 ctype.CallStatus* 对齐，这里给出换算关系。
	CallStatusOffset = 1
)

// IsTerminal 终态判断：终态会话不再接受接听/加入/邀请，也不再重复发补丁。
func IsTerminal(status SessionStatus) bool {
	return status == SessionStatusEnded || status == SessionStatusMissed ||
		status == SessionStatusRejected || status == SessionStatusCanceled
}

// CallMsgStatus 会话终态 → 聊天锚点消息状态。
func CallMsgStatus(status SessionStatus) int32 {
	return int32(status) - CallStatusOffset
}

// CallSession 通话主表（对应一次呼叫流程）
type CallSession struct {
	models.Model
	RoomID         string        `gorm:"type:varchar(64);uniqueIndex;not null;comment:LiveKit房间ID/业务唯一ID" json:"room_id"`
	CallerID       string        `gorm:"type:varchar(64);index;not null;comment:发起者ID" json:"caller_id"`
	ConversationID string        `gorm:"type:varchar(64);index;comment:会话ID" json:"conversation_id"`
	CallType       int8          `gorm:"type:tinyint;default:1;comment:通话类型:1-私聊,2-群聊" json:"call_type"`
	CallMode       int8          `gorm:"type:tinyint;default:1;comment:通话模式:1-语音,2-视频" json:"call_mode"`
	Status         SessionStatus `gorm:"type:tinyint;default:1;index;comment:状态:1-待接听/进行中,3-已结束,4-未接听,5-拒接,6-已取消" json:"status"`
	StartTime      *time.Time    `gorm:"type:datetime;comment:接通时间" json:"start_time"`
	EndTime        *time.Time    `gorm:"type:datetime;comment:挂断时间" json:"end_time"`
	Duration       int32         `gorm:"type:int;default:0;comment:通话时长(秒)" json:"duration"`
}
