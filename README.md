# 呼呼鍋物 Laravel Go

呼呼鍋物官網：前台形象首頁 ＋ 後台管理（最新消息 CMS、圖片上傳、訂單管理）＋ 購物車與訂單結帳，全站跑在 [Laravel Go](https://laravel.com/go/docs)（Go 1.27、SQLite、server-rendered views）。

## 目錄結構

```text
laravel-go/
├── README.md                 # 本文件
├── deploy-dev.sh             # 本機一鍵啟動：migrate → db:seed → laravel dev
├── specs/                    # spec-kit 規格、plan、tasks（001 前台／002 後台／003 購物車）
├── .specify/                 # spec-kit 骨架
└── app/                      # Laravel Go 應用（module app）
    ├── main.go bootstrap/ routes/ handlers/ models/
    ├── database/migrations/ database/seeders/
    ├── resources/views/      # 前台＋後台 html/template
    │   ├── home.html menu.html cart.html checkout.html
    │   ├── order_success.html order_lookup.html
    │   ├── shared/           # 前台 header／footer
    │   └── admin/            # 登入／消息／上傳／訂單
    ├── public/css/           # site.css（前台）admin.css（後台）
    └── tests/feature/        # home／admin／cart 測試
```

## 快速開始

需求：Go 1.27+、Node.js（目前前台純 views＋CSS，不需 `npm run build`）、Laravel CLI（`laravel`）。

```powershell
cd app
laravel migrate   # 建表（SQLite：storage/database.sqlite）
laravel db:seed   # 種子資料：7 道鍋、5 則消息、7 間店、3 則好評、admin 帳號
laravel dev       # 開站 http://localhost:8000
```

或在根目錄執行 `./deploy-dev.sh`（Git Bash／WSL／Linux／macOS），一次跑完 migrate、db:seed 與 `laravel dev`（無 `laravel` CLI 時自動改用 `go run .`）。

測試：`go test ./...`（含首頁、登入、CRUD、上傳、結帳全鏈、狀態機、限流）。

## 帳號與頁面

| 入口 | 路徑 | 說明 |
|---|---|---|
| 前台首頁 | `/` | Hero、5 特色、人氣鍋物、最新消息、品牌故事、分店、好評 |
| 菜單／購物車／結帳 | `/menu` `/cart` `/checkout` | session 購物車、到店付款 |
| 訂單查詢 | `/order/lookup` | 編號＋電話查狀態 |
| 後台登入 | `/backend/login` | `admin@admin.com`／`Admin@123`（本機種子、上線前請更換） |
| 後台 | `/backend/news` `/backend/uploads` `/backend/orders` … | 消息 CRUD、圖庫、訂單＋狀態機 |

主要 API：`GET /api/menu`、`GET /api/cart`、`POST /api/cart/items`、`PATCH /api/cart/items/{dish}`、`DELETE /api/cart[/items/{dish}]`、`POST /api/orders`（限流 30/min）、`GET /api/orders/lookup`、`PATCH /backend/orders/{id}/status`。

## 規格文件

`specs/001-hotpot-frontend`、`002-admin-backend`、`003-shopping-cart` 各有 `spec.md`、`plan.md`、`tasks.md`，需求變更先改 spec 再動程式。

## 已知決議（上線前檢查）

- 資料庫預設 SQLite 檔；要換 Postgres 改 `app/.env` 的 `DATABASE_URL` 與 `bootstrap/app.go` 的 Driver。
- 圖片上傳存原檔（PNG／JPG／GIF≤5MB）；WebP 需要 CGO（libwebp），有 C 工具鏈再開 `handlers/admin/uploads.go` 的 `webpEnabled`。
- `CAPTCHA_TEST_CODE` 環境變數只給測試用，正式機不要設。
- 更換 `APP_KEY`、admin 密碼，`APP_DEBUG=false`。

## 正式機部署（CloudPanel Reverse Proxy）

CloudPanel 沒有 Go 應用類型，正式機用 Reverse Proxy：先在 CloudPanel 建站（網域 `huhu-demo.ai-tracks.com` → Reverse Proxy Url `http://127.0.0.1:8000`），再在伺服器專案根目錄跑 `./deploy-prod.sh`。Script 會建立 production `.env`（範本 `app/.env.production.example`）、編譯 `app/huhu-server`、跑 migrate／seed、安裝並啟動 systemd 服務（範本 `deploy/huhu-demo.service`），最後檢查 `/up`。

```bash
SITE_USER=ai-tracks-huhu-demo ./deploy-prod.sh
```

多開站台時每個站用自己的 port，例如 `SERVER_PORT=8001 SITE_USER=<site-user> SERVICE_NAME=<name> ./deploy-prod.sh`，Reverse Proxy Url 的 port 要和程式監聽 port 一致。
