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

package handler

import (
	"github.com/beaver-im/beaver-server-call/common/response"
	"errors"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/logic"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/svc"
	"github.com/beaver-im/beaver-server-call/app/call/call_api/internal/types"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func StartCallHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.StartCallReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		// 参数校验
		if req.ConversationId == "" {
			response.Response(r, w, nil, errors.New("会话ID不能为空"))
			return
		}
		if req.CallType != 1 && req.CallType != 2 {
			response.Response(r, w, nil, errors.New("通话类型不合法"))
			return
		}
		if req.CallMode != 1 && req.CallMode != 2 {
			response.Response(r, w, nil, errors.New("通话模式不合法"))
			return
		}

		l := logic.NewStartCallLogic(r.Context(), svcCtx)
		resp, err := l.StartCall(&req)
		response.Response(r, w, resp, err)
	}
}
