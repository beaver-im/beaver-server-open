# Beaver 开放平台工程手册

给人顺着读、给 AI 按任务查。适用仓库：`beaver-server-open`。

**定位**：Go / go-zero 开放平台服务；`open_api` 统一承载开放 API、控制台、WebSocket 与机器人事件消费。最后核验：2026-11-25。

## 结构标准

1. 一个目录是一章：`01-architecture/`、`02-layout/` …。
2. 章首固定为 `README.md`，只写编号、说明和小节目录。
3. 小节使用 `01-主题.md`，标题为 `# N.1 主题`；全书目录列全小节。
4. 参考页不计章号；新增/删除/改名文档同步 `knowledge-checks.json`。
5. 手册描述工程架构与规范，不写产品需求、路线图或任务流水账。

## 怎么读

- 找文件：[工程目录](directory.md)
- 第一次接手：[术语](glossary.md) → 第 1–3 章 → 第 5 章
- 加开放接口：第 3 章；改模型/迁移：第 4 章
- 协作者护栏：[AGENTS.md](../AGENTS.md)

## 目录

### 参考

- [工程目录](directory.md)
- [术语表](glossary.md)

### 章与小节

1. [架构与边界](01-architecture/README.md)
   - [1.1 单进程模型与启动链路](01-architecture/01-单进程模型与启动链路.md)
   - [1.2 团队边界与机器人事件](01-architecture/02-团队边界与机器人事件.md)
2. [目录与规范](02-layout/README.md)
   - [2.1 仓根分层](02-layout/01-仓根分层.md)
   - [2.2 改动落点与命名](02-layout/02-改动落点与命名.md)
3. [契约与身份](03-contracts/README.md)
   - [3.1 HTTP 契约与生成](03-contracts/01-HTTP-契约与生成.md)
   - [3.2 OAuth、统一票与 WebSocket](03-contracts/02-OAuth统一票与WebSocket.md)
   - [3.3 保护面与 S2S 出站](03-contracts/03-保护面与S2S出站.md)
4. [数据与一致性](04-data/README.md)
   - [4.1 开放域模型](04-data/01-开放域模型.md)
   - [4.2 迁移、种子与凭据](04-data/02-迁移种子与凭据.md)
5. [构建与运行](05-build/README.md)
   - [5.1 配置与部署](05-build/01-配置与部署.md)
   - [5.2 验证与诊断](05-build/02-验证与诊断.md)
6. [决策与文档维护](06-decisions/README.md)
   - [ADR 0001 单进程与统一票据](06-decisions/0001-单进程与统一票据.md)
   - [ADR 模板](06-decisions/template.md)

## 验证边界

`node scripts/check-knowledge.mjs` 只校验文档登记、链接、路径和章节顺序；不等于编译、OAuth/WS 测试、安全审计或部署验证。
