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

// A 主体（beaver-server）核心能力 S2S 出入参类型（account 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type UserInfo struct {
	UserID    string `json:"userId,omitempty"`
	NickName  string `json:"nickName,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"userType,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type UserInfoReq struct {
	UserID string `json:"userId,omitempty"`
}

type UserInfoRes struct {
	UserInfo *UserInfo `json:"userInfo,omitempty"`
}

type UserListInfoReq struct {
	UserIDList     []string `json:"userIdList,omitempty"`
	SinceTimestamp int64    `json:"sinceTimestamp,omitempty"`
}

type UserListInfoRes struct {
	UserInfo map[string]*UserInfo `json:"userInfo,omitempty"`
}
