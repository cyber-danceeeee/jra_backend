# JRA 本地后端

Go + MySQL 后端，提供 React 页面所需的本地登录、余额、维护状态、目录、赔率快照、投注演示和照会接口。这里的账户、订单和余额只属于本地系统，不连接 JRA 的投注服务。

## 本地运行

1. 创建 MySQL `jra` 数据库，按编号依次导入 `database/001_initial_schema.sql` 至 `database/006_bet_stage_requests.sql`。
2. 在 Nacos 的 `public / DEFAULT_GROUP / jra` 发布完整的 YAML 配置。数据库 DSN 必须写在该配置的 `database.mysql.dsn`；进程不再读取本地 `configs/jra.yml` 或 `JRA_DB_DSN`。
3. 在不提交到 Git 的 `.env.local` 设置 `JRA_NACOS_ADDR`、`JRA_NACOS_USERNAME` 和 `JRA_NACOS_PASSWORD`。可选设置 `JRA_NACOS_DATA_ID`、`JRA_NACOS_GROUP`、`JRA_NACOS_NAMESPACE`，默认分别为 `jra`、`DEFAULT_GROUP`、`public`。
4. 执行 `make demo-user` 创建本地演示账户，登录信息保存在忽略提交的 `.demo-login.local`。
5. 执行 `make run`，监听端口取自 Nacos 配置。

```sh
make demo-user
make run
```

本地演示余额可通过 `make wallet-adjust DIRECTION=credit AMOUNT=1000` 或 `DIRECTION=debit` 调整。真实银行和 PayPay 入金尚未接入。

## 接口与测试

业务接口及数据来源见 [CLIENT_API.md](CLIENT_API.md)。`POST /sp/pw_741_i.cgi`、`/sp/pw_771_i.cgi`、`/sp/pw_762_i.cgi` 已接收源站形状的阶段请求；目前只记录请求草稿，不代表受理投注。缺少的响应资料见 [TODO_SOURCE_BET_RESPONSES.md](TODO_SOURCE_BET_RESPONSES.md)。

```sh
go test ./internal/nacosconfig ./internal/admin ./internal/client ./internal/wallet
go test -run '^$' ./...
```

## Docker 部署（MySQL 8）

服务器需安装 Docker、Docker Compose、Go（版本与 `go.mod` 一致）、`make` 和 `openssl`。`scripts/jra.sql` 随代码仓库提供。在服务器项目目录运行：

```sh
make run-docker
make docker-credentials
```

首次部署会创建 MySQL 8 容器、`jra` 数据库和 `jra_app` 用户，随机生成应用用户及 root 密码，并把 `scripts/jra.sql` 自动导入空数据卷。密码保存在 `deployments/docker-compose/.env`，不会提交到 Git；`make docker-credentials` 显示宿主机连接信息和容器内后端 DSN。MySQL 只映射到服务器本机 `127.0.0.1:13306`，后端只映射到 `127.0.0.1:8080`。

Nacos 的连接信息统一保存在服务器私有的 `deployments/docker-compose/.env`，示例见 `deployments/docker-compose/.env.example`。部署脚本会为已有 `.env` 补上缺少的 `NACOS_ADDR`、`NACOS_USERNAME`、`NACOS_DATA_ID`、`NACOS_GROUP`、`NACOS_NAMESPACE` 和空的 `NACOS_PASSWORD`；填写密码后才能启动新版后端。修改连接信息只需更新 `.env` 并重新创建后端容器，无需重新构建镜像。Docker 镜像不包含 YAML 配置。Nacos 中 `database.mysql.dsn` 的主机应为 Docker Compose 服务名 `mysql:3306`，不能使用 `localhost:13306`：后者在后端容器中指向容器自身。更新 Nacos 内容后重启后端以加载新配置。

后续执行 `make run-docker` 会更新后端容器并沿用原有 MySQL 数据卷和密码。Docker 的初始化 SQL 只会在数据卷为空时运行；若要修改现有库，应使用新的迁移脚本，切勿删除数据卷来重复导入。`scripts/jra.sql` 是带用户、会话及余额数据的完整导出。查看服务状态：

```sh
cd deployments/docker-compose
docker compose ps
docker compose logs -f mysql jra
```

## 服务器站点与自动部署

服务器使用宝塔现有的 `jra.tophone.cc` HTTPS 站点，站点目录为 `/www/wwwroot/jra.tophone.cc`。将 `deployments/nginx/jra.tophone.cc.proxy.conf` 放到 `/www/server/panel/vhost/nginx/extension/jra.tophone.cc/` 后，Nginx 会把 `/api/v1/` 和三个投注 CGI 的 POST 请求转发到本机 `127.0.0.1:8080`。CGI 的 GET 请求仍由 React 处理。修改后执行 `nginx -t && /www/server/nginx/sbin/nginx -s reload -c /www/server/nginx/conf/nginx.conf`。

自动部署脚本 `scripts/deploy-server.sh` 每次检查前后端 `main` 分支。发现新提交时，它分别运行测试和构建，更新后端 Docker 容器，或将前端 `dist/` 同步到站点目录。服务器上的 `deployments/systemd/jra-deploy.service` 与 `.timer` 每两分钟触发检查；日志可用 `journalctl -u jra-deploy.service` 查看。脚本保留站点目录中不属于构建产物的文件，数据库卷也不会因前端部署而重建。
