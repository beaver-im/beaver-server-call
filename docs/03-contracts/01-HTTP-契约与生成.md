# 3.1 HTTP 契约与生成

[返回本章](README.md) · [全书目录](../README.md)

## 总入口

`app/call/call_api/call_api.api` 使用单链 import：

```text
types.api → call.api → webhook.api
```

单链用于固定 goctl 生成顺序。新增业务契约必须插入链中的正确位置，不能改成无序多 import。

在 `app/call/call_api/` 执行：

```sh
goctl api go -api call_api.api -dir . --home ../../template
```

旧注释中的 `../../../template` 会越过本仓，不应照抄。先改 `.api`，再生成 handler/routes/types；生成物不手改。

## 业务路由

所有受保护业务接口位于：

```text
/beaver-call/api/call/call/v1/
```

| 方法 | action | 用途 |
|---|---|---|
| POST | `start` | 发起通话 |
| POST | `token` | 接听并获取令牌 |
| POST | `hangup` | 挂断或拒绝 |
| POST | `add_member` | 群聊中途加入 |
| GET | `participants` | 当前成员列表 |
| POST | `invite` | 邀请成员入场 |

新增接口使用独立 Req/Res，明确房间、用户、状态和错误语义。handler 不写业务，logic 不直接依赖 HTTP 框架对象。

## 同步范围

契约变化需检查桌面/移动客户端、gateway 路由、测试和错误处理。HTTP 状态码成功不等于通话状态已收敛，客户端仍须识别统一响应与后续事件。

[返回本章](README.md) · [全书目录](../README.md)
