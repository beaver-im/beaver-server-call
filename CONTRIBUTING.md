# 🤝 Contributing to Beaver Server Call

Thank you for your interest in contributing to **beaver-server-call**! This guide covers repository setup, engineering conventions, and the pull request workflow.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Getting Help](#getting-help)

## 📜 Code of Conduct

By participating in this project, you agree to uphold a respectful, collaborative, constructive, and professional community environment.

## 🎯 How Can I Contribute?

### 🐛 Reporting Bugs

Check existing issues first to avoid duplicates, then open an issue with reproduction steps, expected vs. actual behavior, Go/LiveKit/MySQL environment details, and redacted logs.

### 💡 Suggesting Enhancements

Open an issue describing the problem statement, proposed solution, and any impact on `app/call/call_api/api/*.api` contracts or LiveKit session handling.

### 🔧 Code Contributions

1. **Fork** `https://github.com/beaver-im/beaver-server-call`
2. **Create** a feature branch (`git checkout -b feature/your-feature`)
3. **Implement** and verify your changes
4. **Submit** a pull request

## 🛠️ Development Setup

### Prerequisites

- Go >= 1.26 (pinned in [go.mod](go.mod): `1.26.8`)
- `goctl` (matching go-zero `v1.7.4`)
- MySQL >= 8.0 (`beaver_call`)
- Redis >= 6.0
- ETCD >= 3.5
- RocketMQ & LiveKit server

### Local Development

```bash
# 1. Clone your fork
git clone https://github.com/YOUR_USERNAME/beaver-server-call.git
cd beaver-server-call

# 2. Add upstream remote
git remote add upstream https://github.com/beaver-im/beaver-server-call.git

# 3. Install dependencies
go mod tidy

# 4. Initialize beaver_call database and tables
go run main.go -db

# 5. Build & test
go build ./...
go test ./...
```

## 📝 Coding Standards

- **Go Style**: Follow [Effective Go](https://golang.org/doc/effective_go.html), format with `gofmt`, and check with `go vet ./...`.
- **Contract-First**: `.api` files under `app/call/call_api/api/` are the source of truth. Regenerate handler/routes/types using `--home ../../template` instead of hand-editing generated files:
  ```bash
  cd app/call/call_api
  goctl api go -api call_api.api -dir . --home ../../template
  ```
- **Copyright Header**: Keep the Apache-2.0 license header (`SPDX-License-Identifier: Apache-2.0`) on Go source files.
- **Database & Cross-Repo Boundary**: This repo exclusively owns `beaver_call`. Cross-service calls to core IM capabilities go through `remote/server` S2S HTTP APIs via `gateway_api`.
- **Logging**: Use `utils/beaverlog` (`logger.Info / Warn / Error(model.LogMsg{Text, Data})`), with Chinese `text` and structured `data`. Never log LiveKit secrets, tokens, or DSNs.
- **Handbook Check**: Run `node scripts/check-knowledge.mjs` whenever modifying `docs/` or `AGENTS.md`.

For full engineering rules, see [AGENTS.md](AGENTS.md) and [docs/README.md](docs/README.md).

## 📝 Commit Guidelines

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>[optional scope]: <description>
```

Common types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`.

## 🔄 Pull Request Process

1. Rebase onto `upstream/main`:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```
2. Run checks:
   ```bash
   gofmt -s -w .
   go vet ./...
   go test ./...
   node scripts/check-knowledge.mjs
   ```
3. Update `.api` definitions, generated code, `README.md`, and `docs/` in the same PR when contracts or boundaries change.

## 🆘 Getting Help

- **Issues**: [GitHub Issues](https://github.com/beaver-im/beaver-server-call/issues)
- **Email**: [751135385@qq.com](mailto:751135385@qq.com)
- **QQ Group**: [1013328597](https://qm.qq.com/q/82rbf7QBzO)
