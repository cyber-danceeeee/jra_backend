# JRA 本地后端

Go + MySQL 后端，提供 React 页面所需的本地登录、余额、维护状态、目录、赔率快照、投注演示和照会接口。这里的账户、订单和余额只属于本地系统，不连接 JRA 的投注服务。

## 本地运行

1. 创建 MySQL `jra` 数据库，按编号依次导入 `database/001_initial_schema.sql` 至 `database/006_bet_stage_requests.sql`。
2. 在本地 `.env.local` 设置 `JRA_DB_DSN`。可参考 `configs/jra.yml` 的 DSN 格式；不要将真实密码写入配置文件。
3. 执行 `make demo-user` 创建本地演示账户，登录信息保存在忽略提交的 `.demo-login.local`。
4. 执行 `make run`，默认监听 `127.0.0.1:8080`。

```sh
make demo-user
make run
```

本地演示余额可通过 `make wallet-adjust DIRECTION=credit AMOUNT=1000` 或 `DIRECTION=debit` 调整。真实银行和 PayPay 入金尚未接入。

## 接口与测试

业务接口及数据来源见 [CLIENT_API.md](CLIENT_API.md)。`POST /sp/pw_741_i.cgi`、`/sp/pw_771_i.cgi`、`/sp/pw_762_i.cgi` 已接收源站形状的阶段请求；目前只记录请求草稿，不代表受理投注。缺少的响应资料见 [TODO_SOURCE_BET_RESPONSES.md](TODO_SOURCE_BET_RESPONSES.md)。

```sh
go test ./internal/client ./internal/wallet
go test -run '^$' ./...
```
