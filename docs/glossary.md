# 术语表

| 术语 | 本仓含义 |
|---|---|
| open_api | 唯一业务进程，承载开放 API、控制台、WS 和 MQ 消费 |
| OAuth 应用 | 外部开发者应用，凭据与 OAuth 配置保存在 `OpenOAuth` |
| 数字伙伴 | 可外部运行的数字化身份；票据 `styp=digital` |
| 服务票 | 内部服务票据；`styp=service`、`sub=clientId` |
| 统一票 | 数字伙伴与服务均使用的 JWT，受众 `open:api` |
| auth_public | 统一换票与 S2S 换票公开 group |
| ws_public | 数字伙伴 WebSocket 公开 group |
| JwtS2s | 机器票验签闸门，注入 sub/styp/scope |
| OAPI | 开放平台 API；回复消息走 `agent/send_message` |
| RemoteProxy | 出站地址与凭据注册表 |
| beaver_open | 本仓独占 MySQL 数据库 |
| ws_bot_push_topic | IM 机器人事件投递主题，由本服务消费 |
