# Tasks: 內容 DB 化與 .env 分工

**Input**: Design documents from `/specs/005-db-driven-content/`

**Prerequisites**: plan.md（已定：features 表＋site_settings 鍵值表、`.env` 只放部署設定）、spec.md（盤點結論、US1 特色與文字、US2 .env 分工、US3 後台 CRUD）

## Phase 1: US1＋US2 內容進 DB（P1）🎯 MVP

**Goal**: 特色與網站文字由 DB 顯示；改 DB 即變，不改程式、不用重啟；`.env` 分工定死並寫進範本註解。

**Independent Test**: 跑 seed 後開 `/` 畫面與目前相同；改 features 一列標題與 `brand_name` 設定後重新整理即反映；`go test ./tests/feature/ -count=1` 全綠。

- [ ] T001 [US1] 驗證設定注入方式：查框架模板函式註冊方式是否支援自訂函式（參考 `vite` 函式作法）；決定「模板函式」或「PageData.Site 欄位」二擇一，寫回 plan.md Structure Decision
- [ ] T002 [US1] 新增 migration `0001_01_01_000005_create_features_settings_tables.go`：`features`（id、icon、title、desc、sort、enabled、timestamps）、`site_settings`（id、key 唯一、value、timestamps），並登記進 `migrations.go` 的 `All`
- [ ] T003 [US1] 新增 `models/feature.go`：`ListFeatures`（enabled=true、sort 升冪）
- [ ] T004 [US1] 新增 `models/setting.go`：`GetSetting(r, key)`、`SiteSettings(r)`（一次讀全部鍵值成 map）、預設值 map（單一處定義，同目前文案，含品牌名、百元鍋物小字、Hero、主張、故事、收尾、價格下限文字、LINE 連結、頁尾版權）
- [ ] T005 [US1] 改 `database/seeders/seeders.go`：新增 `seedFeatures`、`seedSettings`，只在表為空時寫入，文字取自目前 `show.go` 與各模板現行字串；`database()` 依序呼叫並處理錯誤
- [ ] T006 [US1] 改 `handlers/home/show.go`：移除寫死的 5 項 Features 陣列，改查 `ListFeatures`；PageData 帶入設定（依 T001 結果）
- [ ] T007 [US1] 改模板品牌與文案來源：`shared/header.html`、`shared/footer.html` 的 logo 與版權、`home.html` 的 title/meta、Hero、主張、故事、收尾、價格文字與四張照片路徑（FR-003），改讀設定；各前台頁（menu、cart、checkout、order_lookup、order_success）與後台登入／側欄品牌同步（依 T001 注入方式）
- [ ] T008 [US1] 新增／調整測試：`home_test.go` 改以 DB 種子為準（特色標題、品牌名斷言）；新增「改 DB 設定後畫面跟著變」與「設定缺鍵走預設兜底」測試
- [ ] T009 [US2] 鎖定 `.env` 分工：在 `app/.env.example` 與 `app/.env.production.example` 頂部加註解（內容型鍵值進 DB，本範本只放部署與密鑰設定）；README「已知決議」補一行指向本規格
- [ ] T010 [US1/US2] Phase 1 驗收：`go test ./tests/feature/ -count=1` 全綠；搜尋 `show.go` 無特色字串、搜尋 `.env` 範本無內容鍵值；本機開 `/` 與改名前畫面一致

**Checkpoint**: US1＋US2 可用：所有可見內容來自 DB，`.env` 只管部署。

---

## Phase 2: US3 後台 CRUD（P2）

**Goal**: 管理員在後台維護菜單、分店、評價、特色與網站設定；未登入導回登入頁。

**Independent Test**: 登入後新增分店與菜單、改品牌名設定，前台立即反映；`go test ./...` 全綠。

- [ ] T011 [US3] 後台 handler：比照 `handlers/admin/news.go` 新增 dishes、stores、testimonials、features、settings 的列表／新增／編輯／刪除或啟停（settings 為鍵值表單：key 清單＋value 編輯）
- [ ] T012 [US3] 路由與側欄：在 `routes/web.go` 註冊 `/backend/dishes` 等群組，`handlers/admin/admin.go` 的 `Modules` 加入五組入口（brand 設定查表照 T001 方式）
- [ ] T013 [US3] 模板：五組 admin 列表／編輯模板（沿用 news 模板版式與 `/css/admin.css`），表單 action 全部 `/backend/*`
- [ ] T014 [US3] 測試：admin 未登入導向、五組 CRUD 主路徑（新增→前台可見、停用→前台不見、設定改名→全站品牌同步）
- [ ] T015 [US3] 全量驗證：`go test ./...`、`git diff` 檢查無內容字串殘留在 handler/模板、前台五頁人工開一圈

**Checkpoint**: US3 完成，內容維護不需碰程式與 DB 檔案。

---

## Dependencies & Execution Order

- T001 是地基：注入方式決定 T006–T007 與 T012 的寫法，先做。
- T002 → T003／T004 → T005 → T006／T007 可並行（不同檔案），T008–T010 收尾驗收 Phase 1。
- Phase 2（T011–T015）依賴 Phase 1 的表與模型完成；五組 CRUD 之間可平行。
- 每一 phase 結束後依專案慣例 commit push（只提交該 phase 涉及檔案）。

## Notes

- 不改：既有資料表結構、路由路徑、CSS/JS、訂單流程、SQLite 引擎、`CAPTCHA_TEST_CODE` 測試機制。
- `.env` 自訂鍵讀得到（已驗證框架原始碼），但依 FR-004 不用於內容；`APP_NAME` 維持框架設定，不與 DB `brand_name` 雙寫顯示。
- 種子策略沿用現行模式：表為空才寫；設定被刪鍵時走預設值，不自動補列（避免「刪掉改不掉」）。

## Validation

- 2026-12-16 盤點驗證（本規格建立時）：`handlers/home/show.go` 顯示 dishes/news/stores/testimonials 已查 DB、僅 Features 寫死；migrations 0003/0004 確認四張內容表與訂單表欄位；框架 `config/env.go` 確認 `.env` 全鍵值匯出與 `os.Getenv` 可讀自訂鍵。
- 實作驗證待 Phase 1／2 執行時補上（每 phase 的 Independent Test）。
