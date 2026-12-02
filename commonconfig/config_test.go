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

func TestLoad(t *testing.T) {
	p := RemoteProxy{
		Account:  Endpoint{BaseURL: "http://127.0.0.1:20100", ClientSecret: "sec-account"},
		Platform: Endpoint{BaseURL: "http://127.0.0.1:21600", ClientSecret: "sec-platform"},
		Agent:    Endpoint{BaseURL: "http://127.0.0.1:22300", ClientSecret: "sec-agent"},
	}
	Load(p)

	if got, want := BeaverAccountUrl, "http://127.0.0.1:20100"; got != want {
		t.Errorf("BeaverAccountUrl = %q, want %q", got, want)
	}
	if got, want := BeaverAccountSecret, "sec-account"; got != want {
		t.Errorf("BeaverAccountSecret = %q, want %q", got, want)
	}
	if got, want := AgentSecret, "sec-agent"; got != want {
		t.Errorf("AgentSecret = %q, want %q", got, want)
	}
	if BeaverMessageUrl != "" || SocialUrl != "" {
		t.Errorf("unconfigured should stay empty")
	}
}
