# Beaver Server Open：协作者入口

主手册：[docs/README.md](docs/README.md)。本文件只保留硬约束和任务导航。

## 项目边界

- 本仓是 Go / go-zero 开放平台独立仓，模块名 `github.com/beaver-im/beaver-server-open`；业务进程为 `app/open/open_api`。
- `.api` 是 HTTP 契约事实源。先改 `app/open/open_api/api/*.api`，用本仓 `template/` 生成，再写 logic；不手写等价生成物。
- `open_api` 同时承载开放 API、开发者控制台、WebSocket 和机器人 MQ 消费者；没有 `.proto`，不虚构 RPC 进程。
- 保护面使用 `JwtS2s`，受众 `open:api`；公开换票、OAuth、WebSocket 等 group 仍须完成密钥、票据、归属和重放校验。
- 本仓独占 `beaver_open`，OAuth、Bot、Digital、Knowledge 分包同库。禁止跨库 SQL/JOIN/事务、持有他服务 DSN 或引用他仓 model。
- 出站 A 主体按 Account、Relation、Message、Asset、Notification 内网 API 地址直连，不过 gateway；AI、Doc 使用各自 RemoteProxy。

## 执行边界

- `S2S.Secret`、`S2S.Clients` 与五个 A 主体域地址构造期缺失会 panic。
- 仓根 `main.go -db` 使用源码内本地 DSN，负责建库、AutoMigrate 和默认 OAuth 应用种子；业务启动不执行迁移。
- 修改前检查暂存、未暂存和未跟踪差异；不覆盖他人工作，不擅自暂存、提交、推送、还原。
- 不读取或输出真实密钥、Token、DSN、OAuth 应用凭据或用户隐私；部署、迁移、启动、压测另行授权。
- Go 文件保留完整双语版权头（`SPDX-License-Identifier: Apache-2.0`）；日志 `text` 用中文，结构化数据放 `data`。

## 任务入口

| 任务 | 先读 |
|---|---|
| 进程、启动、机器人消费者与边界 | [第 1 章](docs/01-architecture/README.md) |
| 目录、生成与改动落点 | [第 2 章](docs/02-layout/README.md) |
| OAuth、统一票、WS 与 S2S | [第 3 章](docs/03-contracts/README.md) |
| 数据、迁移、种子与一致性 | [第 4 章](docs/04-data/README.md) |
| 配置、构建、验证与诊断 | [第 5 章](docs/05-build/README.md) |
| 决策与文档维护 | [第 6 章](docs/06-decisions/README.md) |

文档校验：`node scripts/check-knowledge.mjs`；只检查登记、链接、章节和路径。
