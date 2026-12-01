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

package commonconfig

import "testing"

func TestLoadAndTeamSecret(t *testing.T) {
	p := RemoteProxy{
		Beaver: TeamConfig{
			ClientSecret: "sec-beaver",
			Services: map[string]string{
				"account": "http://127.0.0.1:20100",
				"platform": "http://127.0.0.1:21600",
			},
		},
		Ai: TeamConfig{
			ClientSecret: "sec-ai",
			Services:     map[string]string{"agent": "http://127.0.0.1:22300"},
		},
	}
	Load(p)

	if got, want := BeaverAccountUrl, "http://127.0.0.1:20100"; got != want {
		t.Errorf("BeaverAccountUrl = %q, want %q", got, want)
	}
	if got, want := BeaverPlatformUrl, "http://127.0.0.1:21600"; got != want {
		t.Errorf("BeaverPlatformUrl = %q, want %q", got, want)
	}
	if got, want := AiUrl, "http://127.0.0.1:22300"; got != want {
		t.Errorf("AiUrl = %q, want %q", got, want)
	}
	// 未配置的域保持空，装配期 fail-closed 据此拒绝启动。
	if BeaverMessageUrl != "" || SocialUrl != "" || DocUrl != "" || OpenUrl != "" {
		t.Errorf("unconfigured services should stay empty: message=%q social=%q doc=%q open=%q",
			BeaverMessageUrl, SocialUrl, DocUrl, OpenUrl)
	}

	if got, want := TeamSecret("beaver"), "sec-beaver"; got != want {
		t.Errorf("TeamSecret(beaver) = %q, want %q", got, want)
	}
	if got, want := TeamSecret("ai"), "sec-ai"; got != want {
		t.Errorf("TeamSecret(ai) = %q, want %q", got, want)
	}
	if got := TeamSecret("doc"); got != "" {
		t.Errorf("TeamSecret(doc) = %q, want empty", got)
	}
}
