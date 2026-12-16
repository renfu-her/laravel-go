# Implementation Plan: 內容 DB 化與 .env 分工

**Branch**: `005-db-driven-content` | **Date**: 2026-12-16 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/005-db-driven-content/spec.md`

## Summary

把還寫死在程式裡的內容搬進 DB：新增 `features` 表（首頁 5 特色）與 `site_settings` 鍵值表（品牌、Hero、主張、故事、收尾、頁尾、LINE、價格文案），seeders 用目前畫面文案種子寫入（只在表為空時）。前台 handler 改查 DB，設定缺鍵時用模型層預設值兜底。`.env` 維持只放部署與密鑰設定（框架 `config.Env` 本來就匯出全部鍵值供 `os.Getenv` 讀，技術可行但依規格不用於內容）。第二階段補後台 CRUD（dishes、stores、testimonials、features、settings），讓維護者不必直接改 DB。

## Technical Context

**Language/Version**: Go 1.27（Laravel Go，server-rendered views）

**Primary Dependencies**: Laravel Go（`schema.Create` migration、`db.Table` 存取、`config.From`、`os.Getenv`）；`go.laravel.com/db/sqlite` 驅動

**Storage**: SQLite（`DATABASE_URL=sqlite:storage/database.sqlite`），新增兩張表；圖片檔案續留 `app/public/img` 與上傳目錄，DB 只存路徑

**Testing**: `app/tests/feature/` 既有測試打底；新增 DB 驅動顯示與後台 CRUD 測試。注意測試用乾淨 sqlite 檔時 seeder 必須能補齊種子（見 tasks Phase 1）

**Target Platform**: 本機 dev server 與正式機（CloudPanel Reverse Proxy，見根 README 正式機部署）

**Project Type**: Web application（單專案：`app/`＋`specs/`）

**Performance Goals**: 首頁多兩次小表查詢（features、settings），每次請求各一次，SQLite 本地讀取可接受；不做快取（設定量小，先求簡單一致）

**Constraints**: 不改既有表結構與路由；不改 CSS/JS 與模板骨架；`.env` 不新增內容型鍵值

**Scale/Scope**: Phase 1 約 8 檔（migration、2 model、seeder、home handler、共用模板注入、測試）；Phase 2 約 12 檔（5 組後台 handler＋模板＋Modules＋測試）

## Constitution Check

GATE: 模板 constitution 尚未實質化（全為佔位符），無可執行的門檻。本變更新增兩張表與後台模組，無新依賴；安全模型沿用 `RequireAdmin`。`.env` 分工是決策紀錄而非程式限制，靠 code review 與搜尋驗收（SC-005）把關。

## Project Structure

### Documentation (this feature)

```text
specs/005-db-driven-content/
├── spec.md               # 盤點結論、user stories、FR 與驗收
├── plan.md               # 本文件（技術路徑）
└── tasks.md              # 執行任務（下一步產出）
```

### Source Code (repository root)

```text
app/
├── database/
│   ├── migrations/
│   │   └── 0001_01_01_000005_create_features_settings_tables.go  # 新增兩表
│   └── seeders/seeders.go                                         # 新增 seedFeatures、seedSettings
├── models/
│   ├── feature.go          # ListFeatures（enabled＋sort）
│   └── setting.go          # GetSetting(key, fallback)、SiteSettings map、預設值
├── handlers/
│   ├── home/show.go        # Features 改查 DB；PageData 加 Site 設定
│   ├── menu・cart・order…  # 前台各 handler 帶入品牌設定（依注入方式決定）
│   └── admin/              # Phase 2：dishes・stores・testimonials・features・settings CRUD
├── resources/views/
│   ├── home.html・shared/header.html・shared/footer.html  # 品牌與文案改讀設定變數
│   └── admin/              # Phase 2：各模組列表／編輯模板＋sidebar
└── tests/feature/          # 新增 DB 驅動與後台 CRUD 測試
```

**Structure Decision**: 沿用既有分層（migration 編號續接、model 一檔一實體、seeder 只在表為空時寫）。設定注入方式在 Phase 1 第一個任務先驗證：優先用模板函式（一次注入、所有模板共用，如框架的 `vite` 函式作法）查 `models` 設定；若框架不支援自訂模板函式，退而求其次在各前台 handler 的 PageData 加 `Site` 欄位、後台登入與 shell 共用同一讀法。兩者擇一實作，不併存。

## .env 分工決策（本規格核心）

| 類別 | 放哪裡 | 例 |
|---|---|---|
| 密鑰與部署 | `.env` | `APP_KEY`、`DATABASE_URL`、`SERVER_PORT`、`APP_URL`、`APP_ENV/DEBUG`、session/cache/queue |
| 可見內容（可排序、多筆） | DB 資料表 | dishes、news、stores、testimonials、features |
| 可見內容（單值文字） | DB `site_settings` | 品牌名、Hero 文案、頁尾版權、LINE 連結 |
| 圖片檔案 | 檔案系統 | `app/public/img/*`、上傳目錄；DB 存路徑 |
| 程式與樣式 | 程式碼 | routes、CSS、JS、模板結構 |

技術依據：框架 `config/env.go` 的 `readEnvFiles` 把 `.env` 全部鍵值讀進 map，`Export()` 再匯出到 process env，所以自訂鍵（如 `SITE_NAME`）用 `os.Getenv` 讀得到（現行 `CAPTCHA_TEST_CODE` 即此模式）。拒絕用於內容的原因：無型別與關聯、多筆資料只能塞字串拼接、改值要重啟、沒有後台介面、密鑰與公開文案混雜。證據等級：框架原始碼與現行程式碼已確認，非推測。

## Complexity Tracking

- 拒絕方案 A（全部內容進 `.env` 自訂鍵）：技術可行但維護性差，與 FR-004 牴觸；見上表。
- 拒絕方案 B（設定做單列超寬表）：新增欄位要 migration，後台表單難逐項維護；鍵值表新增鍵不需 migration，選擇鍵值表。
- 拒絕方案 C（前台保留寫死字串、只進清單資料）：品牌與文案仍需改程式，與 US1「改 DB 即變」衝突。
