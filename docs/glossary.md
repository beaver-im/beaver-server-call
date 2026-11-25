# 术语表

| 术语 | 本仓含义 |
|---|---|
| call_api | 唯一业务进程，承载 HTTP 和通话编排 |
| call_rpc | 已并入 call_api 的历史 RPC 概念，不是当前独立进程 |
| LiveKit | 实时音视频房间、参与者令牌与事件回调提供方 |
| room | LiveKit 房间，与本地通话会话关联 |
| CallSession | 本地通话会话模型 |
| CallParticipant | 本地参与者及状态模型 |
| CallSignal | 信令模型；当前未列入根 `main.go -db` 迁移清单 |
| JwtS2s | 入站机器票验签中间件 |
| webhook_public | LiveKit 回调公开 group，不挂 JwtS2s |
| S2S | client_credentials + Bearer 的跨团队 API 调用 |
| RemoteProxy | 出站地址与凭据唯一注册表 |
| beaver_call | 本仓独占 MySQL 数据库 |
| fail-closed | 关键身份或出站配置缺失时构造期 panic |
