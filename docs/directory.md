# 工程目录

路径均相对仓根。

| 路径 | 职责 | 修改提示 |
|---|---|---|
| `main.go` | `-db` 数据库初始化入口 | 不是业务服务；DSN 为源码内本地值 |
| `app/call/call_api/call_api.api` | HTTP 契约总入口 | 保持单链 import 顺序 |
| `app/call/call_api/api/` | 通话、公共类型、回调契约 | 先改契约再生成 |
| `app/call/call_api/call.go` | 业务进程入口 | 装配 REST、ETCD，不执行迁移 |
| `app/call/call_api/internal/handler/` | 生成的路由接入 | 不手写等价实现 |
| `app/call/call_api/internal/logic/` | 通话业务 | 状态机、LiveKit 交互入口 |
| `app/call/call_api/internal/logic/session/` | 会话与参与者状态操作 | 复用状态收敛逻辑 |
| `app/call/call_api/internal/types/` | 生成请求/响应 | 由契约生成 |
| `app/call/call_api/internal/middleware/` | `JwtS2s` 等接入中间件 | 不混淆用户票与机器票 |
| `app/call/call_api/internal/svc/servicecontext.go` | DB、Redis、MQ、remote 装配 | 保持 fail-closed |
| `app/call/call_api/etc/call.yaml` | 本地运行配置 | 不复制真实密钥进文档 |
| `app/call/call_models/` | 会话、参与者、信令模型 | 只属 `beaver_call` |
| `remote/server/`、`types/remote/server/` | A 主体出站 S2S | 不按内部域拆 BaseURL |
| `commonconfig/` | 出站注册表 | Load 灌地址，Init 灌凭据 |
| `template/` | goctl 模板 | 从服务目录用 `../../template` |
| `deploy/docker/` | Dockerfile、根 compose、按域 yaml、config 规则与 start/stop/update | 环境操作需授权 |
| `deploy/k8s/` | Kubernetes 清单（namespace / ConfigMap / Secret / Deployment+Service） | 草稿态，apply 前需渲染占位符 |
| `scripts/check-knowledge.mjs` | 文档只读校验 | 不编译、不测试 |
| `docs/` | 工程手册与 ADR | 不放需求与流水账 |

## 快速定位

- 加通话接口：`api/call.api` → 总入口 import → 生成物 → `internal/logic/`。
- 加状态变化：先看 `logic/session/` 与 `app/call/call_models/`，再决定表和事件。
- 查启动失败：`call.go` → `config.Config` → `svc.NewServiceContext` → `deploy/docker/call/`。
- 查回调问题：`webhook.api` → `internal/logic/livekitwebhooklogic.go` → 会话状态操作。
