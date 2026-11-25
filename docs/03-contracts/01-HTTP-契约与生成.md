# 3.1 HTTP 契约与生成

[返回本章](README.md) · [全书目录](../README.md)

`app/open/open_api/open_api.api` 汇总 `api/*.api`。先改业务契约，再生成 handler/routes/types；生成物不是第二事实源。

在 `app/open/open_api/` 执行：

```sh
goctl api go -api open_api.api -dir . --home ../../../template
```

本仓服务目录比 backend/call 深一层，不能套用它们的 `../../template`。

## 路由面

外部前缀：

```text
/beaver-open/api/open/<group>/v1/<action>
```

保护 group 包括 `oauth`、`im`、`asset`、`bot`、`auth`、`digital`、`agent`；公开 group 包括 `ws_public`、`asset_public`、`secret_public`、`oauth_public`、`login_public`、`auth_public`、`bot_public`。

新增 group 时同步总入口 import、生成物、网关公开/保护配置、调用方与文档。`_public` 文件名不是放行事实，URL group 与网关配置才是。

## 契约规则

- 每接口独立 Req/Res，不用万能 DTO 隐藏权限与状态差异。
- handler 只接入；票据、归属、状态变化与跨域编排放 logic/中间件。
- OAuth/WS 的公开接口必须明确密钥、票据、时间窗、重放和资源归属语义。
- 契约变化同步控制台/外部开发者文档与现有测试，不只检查生成成功。

[返回本章](README.md) · [全书目录](../README.md)
