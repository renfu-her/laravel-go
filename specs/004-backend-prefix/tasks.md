# Tasks: 後台路徑前綴 /admin → /backend

**Input**: Design documents from `/specs/004-backend-prefix/`

**Prerequisites**: plan.md（已定：只換 URL，不搬內部命名）、spec.md（US1 登入入口、US2 全站連結一致）

## Phase 1: US1 後台入口搬移（P1）🎯 MVP

**Goal**: `/backend/login` 可開、可登入；未登入打 `/backend/*` 被導回登入頁；舊 `/admin/*` 404。

**Independent Test**: `go test ./app/tests/feature/ -run 'TestAdminLoginPageRenders|TestAdminGuestsAreSentToLogin' -v` 全綠；手動開 `/admin/news` 為 404。

- [x] T001 [US1] 改 `app/routes/web.go`：`route.Prefix("/admin")` → `route.Prefix("/backend")`
- [x] T002 [US1] 改 `app/handlers/admin/admin.go`：`RequireAdmin` 兩處導向 → `/backend/login`
- [x] T003 [US1] 改 `app/handlers/admin/login.go`：`ShowLogin` 已登入導向、登入成功導向、登出導向 → `/backend/*`
- [x] T004 [US1] 改 `app/handlers/admin/admin.go` 的 `Modules` 表 12 筆 Path → `/backend/*`（側欄＋預設模組導向 `/backend/news` 在 web.go 內同步改）
- [x] T005 [US1] 改 `app/resources/views/admin/login.html`＋`sidebar.html`：表單 action、captcha src／refresh fetch、logo href、登出 action → `/backend/*`
- [x] T006 [US1] 改 `app/tests/feature/admin_test.go` 登入段落＋`app/tests/feature/cart_test.go` 登入段落 → `/backend/login`，先跑登入相關測試驗收 US1

**Checkpoint**: US1 獨立可用：新入口登入成功，舊入口 404。

---

## Phase 2: US2 全站連結一致（P1）

**Goal**: 消息、上传、訂單所有操作與模板連結全走 `/backend/*`，倉內無 URL 殘留。

**Independent Test**: `go test ./...` 全綠；`Select-String /admin` 在 `app/`＋`tests/` 只剩非 URL（`admin.` view 名、`admin-` CSS class 等），無 `/admin/` 殘留。

- [x] T007 [US2] 改 `app/handlers/admin/news.go`：`StoreNews`、`UpdateNews` 導向 → `/backend/news...`
- [x] T008 [US2] 改模板：`news_index.html`、`news_edit.html`、`uploads.html`、`orders_index.html`、`orders_show.html`、`placeholder.html` 內全部 `/admin/` → `/backend/`（action／href／fetch）
- [x] T009 [US2] 改測試其餘段落：`admin_test.go`（news CRUD、upload）＋`cart_test.go`（orders 管理段落）→ `/backend/*`
- [x] T010 [US2] 同步文件：`README.md` 後台路徑表格與主 API 行提及的 `/admin`、`app/routes/web.go` 註解若有 → `/backend`（specs 歷史文件不動）
- [x] T011 [US2] 全量驗證：`go test ./...`＋全倉 `/admin/` 殘留搜尋＋新舊路徑手動（測試）確認

**Checkpoint**: US1＋US2 皆通，搬移收斂。

---

## Dependencies & Execution Order

- T001 → T002–T005 可並行（不同檔案），T006 收尾驗收 US1。
- US2（T007–T010）依賴 US1 完成；T011 最後全量驗證。
- 平行機會：T002／T003／T007（不同 handler 檔）、各模板檔之間可並行。

## Notes

- 不改：package `admin`、view 名 `admin.*`、`/css/admin.css` 與 `admin-*` class、`is_admin`、`admin_captcha_id`。
- 舊路徑不設轉址，fallback 404 即為預期行為。

## Validation (2026-12-09)

- 傳入 `DATABASE_URL` 指向乾淨 sqlite 檔跑 `go test -count=1 ./tests/feature/`：
  後台 15 項中 14 項 PASS（登入頁、未登入導向、驗證碼／密碼拒絕、消息 CRUD、上傳、訂單全鏈路皆走 `/backend/*`）。
- 唯一失敗 `TestTheHomePageRenders` 來自工作區既有前台 WIP（`show.go`／`home.html` 文案與測試期望不一致），與本更名無關。
- 注意：`seeders.go`（既有 WIP）已把種子密碼改為 `Admin@123`，但 `admin_test.go:19`／`cart_test.go:125` 仍用舊 `admin123` 登入；
  驗證時曾暫時改為 `Admin@123` 跑全綠，隨即還原（密碼是你的 WIP 範圍，不在此規格內）。要讓 suite 全綠：把這兩處改為 `Admin@123` 即可。
