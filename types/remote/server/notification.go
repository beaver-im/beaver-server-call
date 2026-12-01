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

// A 主体（beaver-server）核心能力 S2S 出入参类型（notification 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type PushEventReq struct {
	EventType   string   `json:"eventType,omitempty"`
	Category    string   `json:"category,omitempty"`
	FromUserID  string   `json:"fromUserId,omitempty"`
	TargetID    string   `json:"targetId,omitempty"`
	TargetType  string   `json:"targetType,omitempty"`
	PayloadJSON string   `json:"payloadJson,omitempty"`
	ToUserIDs   []string `json:"toUserIds,omitempty"`
	DedupHash   string   `json:"dedupHash,omitempty"`
}

type PushEventRes struct {
	EventID string `json:"eventId,omitempty"`
	Version int64  `json:"version,omitempty"`
}
