# 工程目录

路径均相对仓根。

| 路径 | 职责 | 修改提示 |
|---|---|---|
| `main.go` | `-db` 初始化入口 | 建库、迁移、OAuth 默认应用种子；不是业务进程 |
| `app/open/open_api/open_api.api` | HTTP 契约总入口 | 新增业务契约时 import |
| `app/open/open_api/api/` | OAuth、Bot、Digital、Agent 等契约 | 先改这里再生成 |
| `app/open/open_api/open.go` | 唯一业务进程 | 装配 REST、MQ 消费者、ETCD |
| `app/open/open_api/internal/handler/` | 生成接入层 | 不手写等价实现 |
| `app/open/open_api/internal/logic/` | 开放平台业务 | 普通扩展点 |
| `app/open/open_api/internal/logic/ws/` | WS 与机器人事件消费 | 关注连接归属、事件幂等 |
| `app/open/open_api/internal/types/` | 生成请求/响应 | 由契约生成 |
| `app/open/open_api/internal/middleware/`、`internal/middle/` | 机器票与 OAuth 中间件 | 不混用用户票、服务票、数字伙伴票 |
| `app/open/open_api/internal/svc/servicecontext.go` | DB、Redis、MQ、OAuth、remote 装配 | 保持 fail-closed |
| `app/open/open_api/etc/open.yaml` | 本地配置 | 不复制真实凭据 |
| `app/open/open_models/` | OAuth/Bot/Digital/Knowledge 模型 | 同库分包，只属 `beaver_open` |
| `database/oauth/` | 默认 OAuth 应用种子 | 只在初始化入口调用 |
| `remote/`、`types/remote/` | A 主体、AI、Doc 出站 | 不引用他仓 model |
| `commonconfig/` | 出站地址注册表 | A 主体按域直连 |
| `template/` | goctl 模板 | 从服务目录用 `../../../template` |
| `deploy/docker/` | Dockerfile、根 compose、按域 yaml、config 规则与 start/stop/update | 环境操作需授权 |
| `deploy/k8s/` | Kubernetes 清单（namespace / ConfigMap / Secret / Deployment+Service） | 草稿态，apply 前需渲染占位符 |
| `scripts/check-knowledge.mjs` | 文档只读校验 | 不编译、不测试 |
| `docs/` | 工程手册与 ADR | 不放需求与流水账 |

## 快速定位

- 加开放接口：`api/<域>.api` → 总入口 import → 生成物 → `internal/logic/<域>/`。
- 加票据/WS 能力：先读 `auth_public.api`、`ws_public.api` 与 `internal/middleware/`。
- 加本地表：`app/open/open_models/<域>/` → 根 `main.go -db` 迁移清单。
- 查启动失败：`open.go` → `config.Config` → `NewServiceContext` → `deploy/docker/open/`。
