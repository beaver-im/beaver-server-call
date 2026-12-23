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

/*
RTC 实时信令事件说明 (用于 WebSocket 瞬时通知，不进入持久化聊天记录表)：
1. RTC_INVITE  (呼叫): 发给被叫，显示振铃界面。
2. RTC_MEMBER_INVITED (成员被邀请): 群聊通话中已有成员看到新被邀请人的「呼叫中」状态，不是来电。
3. RTC_CANCEL  (取消): 主叫在对方接听前取消/会话级取消，所有参与者退出。
4. RTC_TIMEOUT (单个振铃超时): 群聊中仅更新被超时的成员状态，不关闭整场通话。
5. RTC_ACCEPTED (接听): 被叫接听，房间成员同步为已接听。
6. RTC_REJECT   (拒绝): 被叫拒绝接听。
7. RTC_HANGUP   (挂断): 通话中任意一方挂断，私聊结束整场，群聊仅该成员离开。
*/

const (
	SignalInvite        = "RTC_INVITE"         // 呼叫邀请（发给被叫，触发电来窗）
	SignalMemberInvited = "RTC_MEMBER_INVITED" // 群聊中已有成员收到「有人被邀请」的状态通知（不触发来电窗）
	SignalCancel        = "RTC_CANCEL"         // 取消呼叫/会话取消
	SignalTimeout       = "RTC_TIMEOUT"        // 单个参与者振铃超时（群聊只更新该成员，不关闭整场）
	SignalAccept        = "RTC_ACCEPTED"       // 接听通话
	SignalReject        = "RTC_REJECT"         // 拒绝接听
	SignalHangup        = "RTC_HANGUP"         // 通话中挂断
)
