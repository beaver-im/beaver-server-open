# 🦫 Beaver Server Open — 海狸 IM 开放平台服务

> 开发与 AI 协作请先读 **[中文工程手册](docs/README.md)** 与 **[AGENTS.md](AGENTS.md)**：`.api` 是 HTTP 契约事实源，先改 `app/open/open_api/api/*.api`，再用本仓 `template/` 生成 handler/routes/types。

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ群](https://img.shields.io/badge/QQ群-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

> **海狸 IM 开放平台独立仓** — 单进程 `open_api` 承载开放 API、开发者控制台、OAuth2 授权登录、数字伙伴 WebSocket、知识源管理与机器人 RocketMQ 事件消费。
>
> **独立可选增值服务**：本仓属于 `beaver-server-package` 下的可选扩展服务；核心仓 [beaver-server](https://github.com/beaver-im/beaver-server) 自身即可形成完整 IM 闭环，**未部署本服务时核心 IM 仍可正常使用**。

**当前版本：[3.0.4](VERSION)**（以仓库根目录 [`VERSION`](VERSION) 为准）

[English](README_EN.md) | [中文](README.md)

---

## ✨ 核心能力

- 🔑 **OAuth2 与统一授权** — 授权码、二维码扫码授权（`oauth_public` / `oauth`）、登录公开面与统一票据签发（`beaver-oauth` 对接）
- 🤖 **机器人与开放接口** — 机器人应用管理（`bot` / `bot_public`）、Secret 鉴权换票（`secret_public`）以及基于 RocketMQ 的机器人事件异步消费
- 🧠 **数字伙伴与知识源** — 数字伙伴配置与通道管理（`digital`）、知识源登记（`knowledge`）与 AI 编排桥接（`agent`）
- 🌐 **长连接与 IM/资源桥接** — 数字伙伴 WebSocket 接入（`ws_public`）、IM 开放消息投递（`im`）与文件凭证桥接（`asset` / `asset_public`）

## 🛠️ 技术栈

| 类别 | 技术 | 说明 |
|------|------|------|
| 语言 / 框架 | Go 1.26.8 + Go-Zero v1.7.4 | 单进程 `open_api`（无独立 RPC 进程） |
| 数据存储 | MySQL 8.0（GORM）+ Redis 6.0 | 独占 `beaver_open` 库（`oauth` / `bot` / `digital` / `knowledge`） |
| 实时与异步 | WebSocket + RocketMQ + ETCD 3.5 | 数字伙伴长连接、机器人事件消费、服务发现 |
| 鉴权 | OAuth2 + `JwtS2s`（`open:api`） | 保护面走机器票；公开面执行票据/归属/重放校验 |
| 跨仓通信 | HTTP S2S（`remote/`） | 直连 A 主体内网服务及 AI / Doc |

## 🏗️ 服务架构与边界

| 服务 | 端口 | 数据库 | 路由前缀 | 说明 |
|------|-----:|--------|----------|------|
| `open_api` | 21900 | `beaver_open` | `/beaver-open/api/open/<group>/v1/*` | 单进程承载开放 API、控制台、WS 与机器人 MQ 消费者 |

```text
第三方应用 / beaver-oauth / 数字伙伴 WS
  └──► gateway_api :20800 ──► open_api :21900
                                 ├──► MySQL (beaver_open) / Redis / RocketMQ
                                 └──► remote/* (S2S HTTP) ──► Account/Relation/Message/Asset/Notification + AI + Doc
```

- **单进程无 RPC**：没有 `.proto` 或独立 `open_rpc` 进程。
- **构造期 fail-closed**：`S2S.Secret`、`S2S.Clients` 及 A 主体 5 个核心服务地址缺失时直接 panic。
- **建库与种子分离**：业务启动不迁移，数据库初始化与默认「海狸IM」OAuth 应用种子仅在根 `main.go -db` 执行。

## 📁 项目结构

```text
beaver-server-open/
├── app/open/
│   ├── open_api/              # 开放平台 HTTP / WS / MQ 进程（api/、etc/、internal/、open.go）
│   └── open_models/           # beaver_open 模型（oauth / bot / digital / knowledge）
├── common/                    # 公共常量、身份、响应与拦截器
├── commonconfig/              # 公共配置与出站地址注册
├── core/                      # MySQL / Redis / RocketMQ / ETCD 客户端封装
├── database/oauth/            # 默认 OAuth 应用初始化种子
├── middleware/                # HTTP 中间件
├── remote/                    # 跨仓出站（beaver 主仓各域 / ai / doc）
├── types/                     # remote 请求与响应 DTO
├── utils/                     # 日志（beaverlog）、JWT、S2S 等工具
├── template/                  # 本仓定制 goctl 代码生成模板
├── deploy/                    # Dockerfile、Compose 与配置脚本
├── build/                     # 构建与本地启动脚本
├── docs/                      # 工程手册（6 章 + 目录 / 术语）
├── scripts/                   # 文档一致性检查脚本
└── main.go                    # 独立建库与默认种子工具：go run main.go -db
```

## 🚀 快速开始

本仓自包含，无需在同级放置 `beaver-server`：

```bash
git clone https://github.com/beaver-im/beaver-server-open.git
cd beaver-server-open
go mod tidy
```

### 1. 初始化数据库与默认 OAuth 应用

需先准备好 MySQL（默认连接见 `main.go`），执行：

```bash
go run main.go -db
```

### 2. 编译与测试

```bash
go build ./...
go test ./...
```

### 3. 契约代码生成

修改 `app/open/open_api/api/*.api` 后，在 `app/open/open_api` 目录执行：

```bash
cd app/open/open_api
goctl api go -api open_api.api -dir . --home ../../../template
```

## 📚 文档与资源

- 📖 **工程手册**: [docs/README.md](docs/README.md)（架构 / 目录 / 契约 / 数据 / 构建 / 决策记录）
- 📖 **文档站**: [https://wsrh8888.github.io/beaver-docs/](https://wsrh8888.github.io/beaver-docs/)
- 📝 [变更记录](CHANGELOG.md) · [安全策略](SECURITY.md)
- 💬 **QQ 群**: [1013328597](https://qm.qq.com/q/82rbf7QBzO)

## 🔗 相关项目

| 类别 | 项目 | 仓库地址 | 说明 |
|------|------|----------|------|
| **主仓** | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | 后端微服务主仓 |
| **客户端** | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | 移动端（Flutter） |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | 桌面端（Electron） |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | 后台管理系统 |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth 授权登录前端 |
| **服务端子包** | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | 开放平台 / 机器人服务（本仓库） |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent 服务（Python） |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | 后台管理接口 `backend_admin` |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | 音视频通话服务（LiveKit） |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | 日志与可观测性服务 |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | 在线文档服务（HTTP + Yjs WS） |
| | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | 圈子与动态服务 |

## 🤝 贡献指南

欢迎通过 Issue / Pull Request 参与贡献，详见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 📄 开源协议与免责声明

本项目基于 [MIT](LICENSE) 协议开源，详见 [LICENSE](LICENSE)。

- 闭源自用商用、二次开源均可免费，但须保留根目录 `LICENSE` 与源码版权注释，上线前端须保留「基于 海狸 IM (Beaver IM)」署名
- 闭源交付第三方、去掉署名或对外 SaaS 收费运营请采购商业授权

完整免责与署名规范：[LEGAL.md](LEGAL.md)
商业授权说明：[版权与商业授权](https://wsrh8888.github.io/beaver-docs/community/license.html)
联系：[751135385@qq.com](mailto:751135385@qq.com)

## ⭐ Star 历史

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-open&type=Date)](https://star-history.com/#beaver-im/beaver-server-open&Date)
