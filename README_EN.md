# 🦫 Beaver Server Open — Beaver IM Open Platform Service

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ Group](https://img.shields.io/badge/QQ-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

> **Standalone Beaver IM open platform** — A single-process Go-Zero service (`open_api`) hosting Open APIs, developer portal endpoints, OAuth2 authorization, digital partner WebSockets, knowledge sources, and RocketMQ bot consumers.
>
> **Optional Value-Added Service**: This repository is an independent, optional add-on under `beaver-server-package`. The core [beaver-server](https://github.com/beaver-im/beaver-server) is a self-contained IM closed loop—**core IM works normally without deploying this service**.

**Current version: [3.0.4](VERSION)** (see [`VERSION`](VERSION))

[English](README_EN.md) | [中文](README.md)

> For development and AI collaboration, read the [Chinese engineering handbook](docs/README.md) and [AGENTS.md](AGENTS.md). `.api` files under `app/open/open_api/api/` are the source of truth for HTTP contracts.

---

## 🌟 Key Features

- 🔑 **OAuth2 & Unified Tickets** — Authorization codes, QR login flows (`oauth_public` / `oauth`), and ticket issuance (`beaver-oauth` integration)
- 🤖 **Bots & Open APIs** — Bot management (`bot` / `bot_public`), secret-based token exchange (`secret_public`), and RocketMQ bot event consumption
- 🧠 **Digital Partners & Knowledge** — Digital partner channels/tokens (`digital`), knowledge source registration (`knowledge`), and AI orchestration bridge (`agent`)
- 🌐 **WebSocket & IM/Asset Bridges** — Digital partner WebSocket connections (`ws_public`), IM messaging (`im`), and asset credential endpoints (`asset` / `asset_public`)

## 🛠️ Technology Stack

| Area | Technology | Notes |
|------|------------|-------|
| Language / Framework | Go 1.26.8 + Go-Zero v1.7.4 | Single-process `open_api` (no separate RPC process) |
| Storage | MySQL 8.0 (GORM) + Redis 6.0 | Exclusive `beaver_open` DB (`oauth` / `bot` / `digital` / `knowledge`) |
| Real-Time & Async | WebSocket + RocketMQ + ETCD 3.5 | Digital partner sockets, bot MQ consumers, service discovery |
| Auth | OAuth2 + `JwtS2s` (`open:api`) | Machine tokens on protected groups; credential/replay checks on public groups |
| Cross-Repo Calls | HTTP S2S (`remote/`) | Direct internal calls to core IM domains, AI, and Online Docs |

## 🏗️ Architecture & Service Boundary

| Service | Port | Database | Route Prefix | Notes |
|---------|-----:|----------|--------------|-------|
| `open_api` | 21900 | `beaver_open` | `/beaver-open/api/open/<group>/v1/*` | Single process for Open API, portal, WebSocket, and bot MQ consumer |

```text
Third-party Apps / beaver-oauth / Digital Partner WS
  └──► gateway_api :20800 ──► open_api :21900
                                 ├──► MySQL (beaver_open) / Redis / RocketMQ
                                 └──► remote/* (S2S HTTP) ──► Account/Relation/Message/Asset/Notification + AI + Doc
```

- **Single process, no RPC**: no `.proto` files or `open_rpc` process.
- **Fail-closed startup**: missing `S2S.Secret`, `S2S.Clients`, or any of the five core IM service URLs panics on startup.
- **DB init separation**: service startup runs no migrations; schema creation and default OAuth app seeding live in `main.go -db`.

## 📁 Project Structure

```text
beaver-server-open/
├── app/open/
│   ├── open_api/              # Open platform HTTP / WS / MQ process (api/, etc/, internal/, open.go)
│   └── open_models/           # beaver_open models (oauth / bot / digital / knowledge)
├── common/                    # Shared constants, identity, response, interceptors
├── commonconfig/              # Shared config and outbound registry
├── core/                      # MySQL / Redis / RocketMQ / ETCD clients
├── database/oauth/            # Default OAuth application seed
├── middleware/                # HTTP middleware
├── remote/                    # Outbound S2S clients (core IM / ai / doc)
├── types/                     # Outbound request/response DTOs
├── utils/                     # Logging (beaverlog), JWT, S2S helpers
├── template/                  # Custom goctl templates
├── deploy/                    # Dockerfile, Compose, and deploy scripts
├── build/                     # Build and local start scripts
├── docs/                      # Engineering handbook (Chinese)
├── scripts/                   # Handbook validation scripts
└── main.go                    # Standalone DB init & seed tool: go run main.go -db
```

## 🚀 Quick Start

This repository is self-contained and builds without `beaver-server` alongside it:

```bash
git clone https://github.com/beaver-im/beaver-server-open.git
cd beaver-server-open
go mod tidy
```

### 1. Initialize Database & Default OAuth App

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

After editing `app/open/open_api/api/*.api`:

```bash
cd app/open/open_api
goctl api go -api open_api.api -dir . --home ../../../template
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
| **Server Subrepos** | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | Open platform & bots (this repo) |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent service (Python) |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | Admin APIs (`backend_admin`) |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | Audio/video call service (LiveKit) |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | Logging & observability service |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | Online docs (HTTP + Yjs WS) |
| | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | Circles & moments |

## 🤝 Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## 📄 License & Legal Disclaimer

Licensed under the [MIT License](LICENSE). See [LICENSE](LICENSE) and [LEGAL.md](LEGAL.md) for attribution and commercial licensing details.

Contact: [751135385@qq.com](mailto:751135385@qq.com)

## ⭐ Star History

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-open&type=Date)](https://star-history.com/#beaver-im/beaver-server-open&Date)
