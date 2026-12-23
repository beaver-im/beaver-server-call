/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 */

package commonconfig

import "strings"

// EtcdConf 是统一 etcd 客户端配置。
// 同时用于业务自身注册/发现与 go-zero zrpc 服务发现。
//
// Hosts 是数组，因为 etcd 本身是集群组件（生产一般 3 或 5 节点），
// 客户端要配多个 endpoint 做故障切换；字段名和类型与 go-zero 的
// discov.EtcdConf 完全一致，保证同一个 yaml 里顶层 Etcd 与 zrpc 嵌套 Etcd 同构。
type EtcdConf struct {
	Hosts []string
	Key   string `json:",optional"`
	User  string `json:",optional"`
	Pass  string `json:",optional"`
}

// Addrs 返回全部 etcd 地址，直接交给 clientv3.Config.Endpoints。
// 空字符串会被剔除，避免配置里多一个空行就导致客户端连不上。
func (c EtcdConf) Addrs() []string {
	out := make([]string, 0, len(c.Hosts))
	for _, h := range c.Hosts {
		if h = strings.TrimSpace(h); h != "" {
			out = append(out, h)
		}
	}
	return out
}
// HTTPDiscoveryName 把 yaml 短名（如 account、open）变成 etcd HTTP 服务发现名（account_api、open_api）。
// 与 gateway ServiceAlias / 默认 {segment}_api 规则一致；勿把 URL 路径段直接当作注册名。
func HTTPDiscoveryName(shortName string) string {
	return strings.TrimSpace(shortName) + "_api"
}
