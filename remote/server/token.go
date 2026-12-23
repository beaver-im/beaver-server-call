/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 */

package server

import (
	"context"
	"errors"
	"fmt"

	remotetype "github.com/beaver-im/beaver-server-call/types/remote"
	"github.com/beaver-im/beaver-server-call/utils/ajax"
)

// GetToken 向指定对端换票：POST /beaver/api/{peer}/auth_public/v1/issue。
func GetToken(ctx context.Context, baseURL, peer, clientID, clientSecret string) (string, int, error) {
	path := fmt.Sprintf("/beaver/api/%s/auth_public/v1/issue", peer)
	out, err := ajax.Post[remotetype.TokenResponse](ctx, baseURL, path, nil, remotetype.TokenRequest{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})
	if err != nil {
		return "", 0, fmt.Errorf("秘钥签发失败(%s): %w", peer, err)
	}
	if out.AccessToken == "" {
		return "", 0, errors.New("秘钥签发响应缺少 accessToken")
	}
	return out.AccessToken, out.ExpiresIn, nil
}