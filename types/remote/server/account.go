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

// A 主体（beaver-server）核心能力 S2S 出入参类型（account 域）
//
// 手写 JSON DTO：字段名与 json tag 与对端 proto 的 JSON 编码逐字段一致，
// 不依赖 protobuf 运行时（无 protoimpl / protoreflect / state）。
package server

type UserInfo struct {
	UserId    string `json:"user_id,omitempty"`
	NickName  string `json:"nick_name,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"user_type,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type UserInfoReq struct {
	UserID string `json:"userID,omitempty"`
}

type UserInfoRes struct {
	UserInfo *UserInfo `json:"user_info,omitempty"`
}

type UserListInfoReq struct {
	UserIdList     []string `json:"user_id_list,omitempty"`
	SinceTimestamp int64    `json:"since_timestamp,omitempty"`
}

type UserListInfoRes struct {
	UserInfo map[string]*UserInfo `json:"user_info,omitempty"`
}
