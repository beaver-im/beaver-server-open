# 3.2 OAuth、统一票与 WebSocket

[返回本章](README.md) · [全书目录](../README.md)

## 统一换票

```text
POST /beaver-open/api/open/auth_public/v1/token
POST /beaver-open/api/open/auth_public/v1/s2s_token
```

- 数字伙伴使用 `dig_xxx` + 密钥；内部服务使用 clientId + clientSecret。
- 两者签发同构 JWT，受众统一 `open:api`。
- 数字伙伴票：`styp=digital`、`sub=DigitalID`。
- 服务票：`styp=service`、`sub=clientId`。
- 下游按 sub/styp/scope 做归属与范围校验；验签不等于资源授权。

OAuth 授权码、令牌、二维码与默认应用数据都在本地 OAuth 模型。修改授权流程必须同步回调地址、一次性 code 消费、票据撤销/过期与重放策略，不能只改签发字段。

## WebSocket

```text
GET /beaver-open/api/open/ws_public/v1/connect?digitalKey=...&ticket=...
```

`ticket` 来自统一换票端点。服务端按 digitalKey 加载外部数字伙伴并校验连接归属；回复不走 WS，统一调用：

```text
POST /beaver-open/api/open/agent_public/v1/send_message
```

Ticket 放 query 会增加日志、代理和浏览器历史暴露风险；现有契约变更需同时评估网关脱敏、访问日志和客户端兼容，不得把完整票据写入日志。

[返回本章](README.md) · [全书目录](../README.md)
