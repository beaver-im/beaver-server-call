# 🦫 Beaver Server Call — Beaver IM Audio/Video Call Service

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ Group](https://img.shields.io/badge/QQ-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

> **Standalone Beaver IM call service** — A single-process Go-Zero + LiveKit signaling backend (`call_api`) managing 1-on-1 and group audio/video call sessions, participants, tokens, and lifecycle webhooks.
>
> **Optional Value-Added Service**: This repository is an independent, optional add-on under `beaver-server-package`. The core [beaver-server](https://github.com/beaver-im/beaver-server) is a self-contained IM closed loop—**core IM works normally without deploying this service**.

**Current version: [3.0.4](VERSION)** (see [`VERSION`](VERSION))

[English](README_EN.md) | [中文](README.md)

> For development and AI collaboration, read the [Chinese engineering handbook](docs/README.md) and [AGENTS.md](AGENTS.md). `.api` files under `app/call_api/api/` are the source of truth for HTTP contracts.

---

## 🌟 Key Features

- 📞 **Call Signaling** — Start calls (`start`), answer and issue media tokens (`token`), and hang up / reject (`hangup`)
- 👥 **Group Call Management** — Mid-call joins (`add_member`), active participant listing (`participants`), and invitations (`invite`)
- 🎙️ **LiveKit Integration** — Room orchestration and LiveKit webhook callbacks (`webhook_public`) without maintaining a custom SFU
- 🔐 **Unified Auth Boundary** — Protected endpoints enforce `JwtS2s` after gateway user authentication

## 🛠️ Technology Stack

| Area | Technology | Notes |
|------|------------|-------|
| Language / Framework | Go 1.26.8 + Go-Zero v1.7.4 | Single-process `call_api` (former `call_rpc` merged in) |
| Real-Time Media | LiveKit | Room management and participant tokens |
| Storage | MySQL 8.0 (GORM) + Redis 6.0 | Exclusive `beaver_call` DB (`CallSession` / `CallParticipant`) |
| Messaging & Discovery | RocketMQ + ETCD 3.5 | Async events and service discovery |
| Cross-Repo Calls | HTTP S2S (`remote/server`) | Calls core `beaver-server` via `gateway_api` |

## 🏗️ Architecture & Service Boundary

| Service | Port | Database | Route Prefix | Notes |
|---------|-----:|----------|--------------|-------|
| `call_api` | 21800 | `beaver_call` | `/beaver-call/api/call/call/v1/*` | Single process for all call orchestration; `webhook_public` handles LiveKit callbacks |

```text
Clients (Flutter / Electron)
  └──► gateway_api :20800 ──► call_api :21800 ──► LiveKit Server
                                 ├──► MySQL (beaver_call) / Redis / RocketMQ
                                 └──► remote/server (S2S HTTP) ──► gateway_api
```

- **Single process, no RPC**: former `call_rpc` was merged into `call_api`; there is no zrpc client or `.proto`.
- **Fail-closed startup**: missing `S2S.Secret` or required `RemoteProxy.Beaver.Services` panics at startup.

## 📁 Project Structure

```text
beaver-server-call/
├── app/
│   ├── call_api/              # Call HTTP service (api/, etc/, internal/, call.go)
│   └── call_models/           # beaver_call models (CallSession / CallParticipant)
├── common/                    # Shared constants, identity, response, interceptors
├── commonconfig/              # Shared config and outbound registry
├── core/                      # MySQL / Redis / RocketMQ / ETCD clients
├── middleware/                # HTTP middleware
├── remote/                    # Outbound S2S client (server)
├── types/                     # Outbound request/response DTOs
├── utils/                     # Logging (beaverlog), JWT, S2S helpers
├── template/                  # Custom goctl templates
├── deploy/                    # Dockerfile, Compose, and deploy scripts
├── build/                     # Build and local start scripts
├── docs/                      # Engineering handbook (Chinese)
├── scripts/                   # Handbook validation scripts
└── main.go                    # Standalone DB initialization tool: go run main.go -db
```

## 🚀 Quick Start

This repository is self-contained and builds without `beaver-server` alongside it:

```bash
git clone https://github.com/beaver-im/beaver-server-call.git
cd beaver-server-call
go mod tidy
```

### 1. Initialize Database

Ensure MySQL is running (see `main.go` for local DSN), then run:

```bash
go run main.go -db
```

### 2. Build & Test

```bash
go build ./...
go test ./...
```

### 3. Regenerate API Code

`app/call_api/call_api.api` uses chained imports (`types.api → call.api → webhook.api`). After editing `.api` files:

```bash
cd app/call_api
goctl api go -api call_api.api -dir . --home ../../template
```

## 📚 Documentation & Resources

- 📖 [Engineering Handbook](docs/README.md) (Chinese)
- 📖 [Full Documentation](https://wsrh8888.github.io/beaver-docs/)
- 📝 [Changelog](CHANGELOG.md) · [Security Policy](SECURITY.md)
- 💬 [QQ Group: 1013328597](https://qm.qq.com/q/82rbf7QBzO)

## 🔗 Related Projects

| Group | Project | Repository | Description |
|-------|---------|------------|-------------|
| **Main** | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | Core backend microservices |
| **Clients** | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | Mobile client (Flutter) |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | Desktop client (Electron) |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | Admin web console |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth login portal |
| **Server Subrepos** | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | Audio/video call service (this repo) |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent service (Python) |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | Admin APIs (`backend_admin`) |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | Logging & observability service |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | Online docs (HTTP + Yjs WS) |
| | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | Open platform & bots |
| | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | Circles & moments |

## 🤝 Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## 📄 License & Legal Disclaimer

Licensed under the [MIT License](LICENSE). See [LICENSE](LICENSE) and [LEGAL.md](LEGAL.md) for attribution and commercial licensing details.

Contact: [751135385@qq.com](mailto:751135385@qq.com)

## ⭐ Star History

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-call&type=Date)](https://star-history.com/#beaver-im/beaver-server-call&Date)
