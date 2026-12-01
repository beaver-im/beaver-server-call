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

package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-call/commonconfig"
	remotetype "github.com/beaver-im/beaver-server-call/types/remote"
	"github.com/beaver-im/beaver-server-call/utils/ajax"
)

// GetToken 用 client_credentials 换一次出站机器票，返回 access_token 与有效期（秒，0 表示对端没给）。
//
// auth 秘钥签发走 Beaver 网关六段路由 POST /beaver/api/account/auth_public/v1/issue（account_api 声明），
// 拿到的票受众是 core:api —— A 主体六个业务面（account/message/relation/asset/
// notification/platform）共用，换一次打全部，所以票缓存挂在 remote/server 的 Client 上即可。
func GetToken(ctx context.Context, clientID, clientSecret string) (string, int, error) {
	body := map[string]string{
		"grant_type":    commonconfig.AuthClientCredentials,
		"client_id":     clientID,
		"client_secret": clientSecret,
	}

	out, err := ajax.Post[remotetype.TokenResponse](ctx, commonconfig.BeaverAccountUrl, "/beaver/api/account/auth_public/v1/issue", nil, body)
	if err != nil {
		return "", 0, fmt.Errorf("秘钥签发失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("秘钥签发响应缺少 access_token")
	}
	return out.AccessToken, out.ExpiresIn, nil
}
