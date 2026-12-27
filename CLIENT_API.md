# 前端业务接口

在本仓库根目录运行 `make run`，本地端口为 8080；前端 Vite 将 `/api/v1` 和阶段 CGI POST 转发到这个端口。`.env.local` 是本机数据库连接配置，不随代码分发。

登录表单现在调用 `POST /api/v1/auth/login`，后端从 MySQL 验证加入者番号、暗証番号和 P-ARS 番号，再设置 HttpOnly 会话 Cookie。`GET /api/v1/auth/session` 用于刷新页面后恢复会话，`POST /api/v1/auth/logout` 注销会话；未登录的业务接口返回 401。登录信息是本地演示账号，不代表真实 JRA 账户。通常投票提交只写入本地 MySQL，状态为 `demo_accepted`。

首次准备数据库时依次执行 `database/001_initial_schema.sql`、`database/002_demo_seed.sql`、`database/003_local_auth.sql`、`database/004_wallet.sql`、`database/005_site_settings.sql`、`database/006_bet_stage_requests.sql`。在后端目录运行 `make demo-user` 生成本地登录账号，凭据写入被忽略提交的 `.demo-login.local`；然后运行 `make run`。压缩包不包含数据库密码或演示账号凭据。

源站形状的阶段请求现接收 `application/x-www-form-urlencoded`：`POST /sp/pw_741_i.cgi`、`/sp/pw_771_i.cgi`、`/sp/pw_762_i.cgi`。目前只有通常投票的演示複勝草稿从 React 发起 `741` 请求。后端把非零业务字段记入 `jra_bet_stage_requests` 并返回暂定 204，不把它当成受理投注，也不扣余额。赔率和 WIN5 的路由已建立，但前端的源站字段组包仍待原始记录；响应页面和后续阶段见 `TODO-source-bet-responses.md`。

维护开关保存在 `jra_site_settings` 的 `id=1` 行。公开接口 `GET /api/v1/site/status` 返回 `maintenanceEnabled`；前端在进入页面和每 15 秒读取一次。开启后，所有前端页面跳转至 `/sp/index.cgi#page01`，登录与业务 API 返回 503。未来后台按钮只需更新该行的 `maintenance_enabled`。本地手动验证可执行 `UPDATE jra_site_settings SET maintenance_enabled=1 WHERE id=1;`，完成后改回 0。

余额保存在 `jra_wallets`，每次增减写入 `jra_wallet_transactions`。本地测试可在后端目录执行 `make wallet-adjust DIRECTION=credit AMOUNT=1000` 或 `DIRECTION=debit`；该命令使用本机演示账号，按流水引用防重复，并在余额不足时拒绝扣减。投注提交在同一个 MySQL 事务内写订单和扣余额。当前没有真实 PayPay／银行入金回调，因此前端入出金页面不直接制造入金成功记录。

| 方法与路径 | 前端用途 | 数据来源 |
| --- | --- | --- |
| `GET /api/v1/site/status` | 全站维护状态 | MySQL `jra_site_settings` |
| `GET /api/v1/client/catalog` | 通常投票、赔率投票、WIN5 页面目录和马匹显示 | 已保存的源站页面快照 |
| `GET /api/v1/client/wallet` | 主菜单购买可能金额、余额确认页 | MySQL `jra_wallets` |
| `GET /api/v1/client/wallet/movements` | 查询余额增减流水 | MySQL `jra_wallet_transactions` |
| `POST /api/v1/client/odds/query` | 按式别、热门排名或选马查询赔率及手动更新 | 已保存的赔率快照 |
| `POST /api/v1/client/bets/regular/quote` | 複勝投票的金额及马号校验 | MySQL `jra_races`、`jra_runners` |
| `POST /api/v1/client/bets/regular/submit` | 同一事务扣余额并生成本地演示受理号，幂等写入订单及明细 | MySQL `jra_wallets`、`jra_wallet_transactions`、`jra_bet_orders`、`jra_bet_order_lines` |
| `POST /api/v1/client/bets/odds/quote` | 赔率投注草稿的服务端金额校验 | 请求数据，只有预览结果 |
| `POST /api/v1/client/bets/win5/quote` | WIN5 草稿的服务端组合数与金额校验 | 请求数据，只有预览结果 |
| `GET /api/v1/client/inquiry` | 最新、受付番号、历史和余额页面 | 余额及购买汇总来自 MySQL；历史示例保留原快照 |
| `GET /api/v1/client/information/links` | 情报页面顶部链接 | MySQL `jra_information_links` |

静态快照从现有前端资料生成：`node scripts/build-api-fixtures.mjs`。生成器自带的表级 CRUD 路由和旧 Swagger 文档已从运行中的路由移除。

赔率和 WIN5 的最终受理接口尚无完整源站响应依据，因此目前只做服务端预览校验。上述赔率、WIN5 和照会快照都不是实时 JRA 数据，也不应被用于真实投注或余额判断。
