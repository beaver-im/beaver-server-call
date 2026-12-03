# 音视频域（call）实现说明

本域只有一个进程 `call_api`：通话编排（原 `call_rpc`）已并入其中，不再有独立 gRPC 服务。

## 目录

```text
app/call/call_api/
  api/                        # call.api / webhook.api / types.api
  internal/logic/             # HTTP 接口业务（handler 已校验入参）
  internal/logic/session/     # 通话编排：create / get / participants / finalize / 状态更新
app/call/call_models/              # 本域库表（call_sessions / call_participants）
remote/server/                # 跨仓 S2S 客户端（beaver-server）
```

## 流程

发起通话（StartCallLogic）：用 `conversation.GetTargetIDByConversation` 解析对方 → `session.Create` 落
`call_sessions` + 初始 `call_participants` → 签 LiveKit Token → S2S 发首条通话消息 → RocketMQ 推 WS 弹窗信令 →
30s 超时定时器（`session.UpdateParticipantStatus` 置超时）。

接听（GetTokenLogic / AddMemberLogic）：`session.Get` 校验身份（群聊允许非初始成员加入）→
`session.UpdateParticipantStatus` 置已接听（顺带把会话置进行中）→ 签 Token → 广播接听信令。

挂断（HangupLogic）：私聊或发起者挂断时 `session.Finalize` 结束会话并给锚点消息追加状态补丁；
群聊只把自己置为拒绝/退出。

Webhook（LiveKitWebhookLogic）：`participant_joined/left` 同步参与者状态；房间无活跃成员或
`room_finished` 时 `session.Finalize`，时长从事件里取。

## 调用方向

- 域内：HTTP logic 直接调 `internal/logic/session` 与 `call_models`（同进程 DB）。
- 跨仓：一律 S2S（`remote/server`，Bearer 机器票）；不连其它仓的 etcd gRPC。
