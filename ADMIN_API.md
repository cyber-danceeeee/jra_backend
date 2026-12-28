# 管理後台接入

管理頁與客戶端共用 React 專案，入口為 `/admin`。後端使用獨立的管理員帳號及 HttpOnly session cookie；一般會員登入不能進入管理後台。

管理員使用帳號與密碼登入。客戶端會員沒有「用戶名」登入欄位，只使用 8 位會員號、暗証番号和 P-ARS；後台新增與編輯會員也按此方式顯示。既有資料庫的 `display_name` 欄位仍保留以相容舊資料，新會員在該必填欄位暫存會員號，不作登入用途。

## 已存在的資料庫

在後端目錄執行（先設定 Nacos 連線資訊；資料庫 DSN 從 Nacos 的 `public / DEFAULT_GROUP / jra` 讀取）：

```sh
make migrate-admin
```

這會執行 `database/007_admin.sql`。新的 Docker 資料卷首次啟動時會自動依序執行 `scripts/jra.sql` 及此遷移；`make run-docker` 也會在啟動後端前對已有資料卷執行這份可重複的新增表遷移。請先備份正式資料庫。

建立首位管理員（密碼至少 12 字；請勿將密碼提交至 Git）：

```sh
export JRA_ADMIN_USERNAME=admin
read -r -s -p 'Admin password: ' JRA_ADMIN_PASSWORD
export JRA_ADMIN_PASSWORD
make create-admin
unset JRA_ADMIN_PASSWORD
```

重啟後端後，前端 `/api/v1/admin/*` 經現有 Vite 或 Nginx 反向代理連到後端。管理員登入接口是 `POST /api/v1/admin/login`；其他管理接口需管理員 session。所有寫入請求需帶 `X-Admin-Request: 1`。

## 列表與操作

每個列表使用 `page`（從 1 開始）及 `pagesize`（1–100），回傳 `{items,total,page,pagesize}`。列表包括用戶、用戶流水、用戶投注、入金、全站流水、投注、賽事與操作紀錄。

管理操作：用戶新增／修改／軟刪除、餘額充值／扣款、入金審核、賽果草稿、賽事結算派彩及維護開關。資金操作與派彩在 MySQL 交易內寫入錢包流水；賽事結算重複提交不會再次派彩。人工賽果規則以每 100 円的正式派彩金額輸入，組合鍵須與已儲存注單一致。官方賽果接口尚未取得，因此目前只提供人工錄入入口。

用戶列表展示加入者番号，以及暗証番号和 P-ARS 番号的設定狀態；原號碼以 bcrypt 雜湊儲存，不能讀回。`POST /api/v1/admin/users/:id/credentials/reset` 接受 `{ "field": "pin" }` 或 `{ "field": "pars" }`，回傳一次性的 `newNumber` 並使該會員現有登入失效。重置操作寫入管理紀錄。

投注列表使用收據號及會員號。`PUT /api/v1/admin/bets/:id` 接受 `raceId`、`betTypeCode`、`combinationKey`、`stakeYen`、`reason`，以及注單讀取時的 `expected`（原賽事、式別、組合、金額、派彩和狀態）。後端會在單一交易中比對原值、更新注單與結算，按已確認賽果重算派彩，將差額記入錢包流水並把修改前後資料與原因寫入管理紀錄。若會員餘額不足以扣回差額，整筆修改會退回，不會留下部分更新。客戶端錢包及照會頁在顯示期間每 5 秒重新讀取資料。

客戶端 PayPay 入金頁現在可以建立**待審核申請**，接口為 `POST /api/v1/client/deposits`。此接口不會向 PayPay 扣款；管理員必須在支付渠道核實到帳後才可審核入帳。
