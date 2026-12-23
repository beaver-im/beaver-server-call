# Beaver Server Call：协作者入口

主手册：[docs/README.md](docs/README.md)。本文件只保留硬约束和任务导航。

## 项目边界

- 本仓是 Go / go-zero 通话独立仓，模块名 `github.com/beaver-im/beaver-server-call`；业务进程为 `app/call/call_api`。
- `.api` 是 HTTP 契约事实源。先改 `app/call/call_api/api/*.api`，用本仓 `template/` 生成，再写 logic；不手写等价 handler/routes/types。
- 原 `call_rpc` 已并入 `call_api`，当前没有 zrpc 客户端。HTTP 编排直接使用本进程 DB、Redis、RocketMQ。
- 业务路由前缀为 `/beaver-call/api/call/call/v1/`；`call.api` 挂 `JwtS2s`，`webhook_public` 是 LiveKit 回调公开面。
- 本仓独占 `beaver_call`。禁止跨库 SQL/JOIN/事务、持有他服务 DSN 或引用他仓 model；A 主体能力经 `RemoteProxy.Beaver` 的 gateway_api 出站。
- `S2S.Secret`、`S2S.Clients` 构造期缺失会 panic；`RemoteProxy.Beaver.Services` 解析后地址缺一也 panic。

## 安全与执行边界

- LiveKit 回调在 handler 用 LiveKit 官方 `webhook.ReceiveWebhookEvent` 验签，logic 校验证件 `Id`/`CreatedAt` 时间窗口并以 Redis `SetNX` 做幂等去重（异常 fail-closed）。
- 仓根 `main.go -db` 是独立数据库初始化入口，使用源码内本地 DSN；不是业务进程，不得对共享环境运行。
- 修改前检查暂存、未暂存和未跟踪差异；不覆盖他人工作，不擅自暂存、提交、推送、还原。
- 不读取或输出真实密钥、DSN、Token 和用户隐私；部署、迁移、启动、压测另行授权。
- Go 文件保留完整双语版权头（`SPDX-License-Identifier: Apache-2.0`）；日志 `text` 用中文，结构化数据放 `data`。

## 任务入口

| 任务 | 先读 |
|---|---|
| 进程、启动、LiveKit 与团队边界 | [第 1 章](docs/01-architecture/README.md) |
| 目录、生成物与改动落点 | [第 2 章](docs/02-layout/README.md) |
| 通话契约、回调与鉴权 | [第 3 章](docs/03-contracts/README.md) |
| 会话、参与者、迁移与一致性 | [第 4 章](docs/04-data/README.md) |
| 配置、构建、验证与诊断 | [第 5 章](docs/05-build/README.md) |
| 决策与文档维护 | [第 6 章](docs/06-decisions/README.md) |

文档校验：`node scripts/check-knowledge.mjs`；只检查登记、链接、章节和路径，不编译、不测试、不联网。
