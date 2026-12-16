# Implementation Plan: 前臺呼呼鍋物官網首頁

**Branch**: `001-hotpot-frontend` | **Date**: 2026-12-09 | **Spec**: `specs/001-hotpot-frontend/spec.md`

## Summary

用 server-rendered views（`web.View`＋`html/template`）實作 `/` 首頁：Header／Hero／5 特色／人氣鍋物 x4／最新消息 x4／品牌故事／全台分店 x7／好評輪播／Footer，內容來自 SQLite 種子資料（與 `002` 共用 News／Dish／Store／Testimonial 表）。不做 Inertia／React、不需 `npm run build`。

## Technical Context

**Language/Version**: Go 1.27, Laravel Go v0.3.0（`go.laravel.com`）

**Primary Dependencies**: 框架內建（routing／web／view／db＋sqlite driver）；無新增依賴

**Storage**: SQLite `sqlite:storage/database.sqlite`（pure Go modernc；取代預設 postgres）；session／cache／queue 沿用 database 遷移

**Testing**: `go build ./...`＋`go test ./...`（feature test 打 `/` 斷言 9 區塊關鍵字）＋本機開站 curl 驗收

**Target Platform**: Windows 本機 `:8000`，部署另議

**Project Type**: Web application（single project，程式在 `app/`，module `app`）

**Performance Goals**: 首頁 TTFB 本機 < 500ms；圖片 `loading="lazy"`（Hero 除外）

**Constraints**: 無橫向捲軸 @375px／1440px；全部外連可點；圖片先用 CSS／SVG 佔位＋正確 `alt`

**Scale/Scope**: 1 頁＋種子資料（dish 4、news 4、store 7、testimonial 3＋、nav 寫死）

## Constitution Check

`constitution.md` 為空白模板無實質 gate；本 plan 無違規（單專案、直接 DB 存取、view 渲染）。通過。

## Project Structure

```text
app/
├── bootstrap/app.go            # Drivers: sqlite；Views 保持
├── routes/web.go               # GET / → home.Show；佔位 /menu /news（003／後續）
├── handlers/home/show.go       # 查 dish/news/store/testimonial → web.View("home", data)
├── models/                     # dish.go news.go store.go testimonial.go（db.Table 查詢）
├── database/migrations/        # 建 dishes/news/stores/testimonials 表
├── database/seeders/           # 截圖內容種子（中文）
├── resources/views/
│   ├── layout.html             # head＋header＋footer＋/css/site.css
│   └── home.html               # 9 區塊＋輪播 JS（<30 行）
├── public/css/site.css         # RWD 全站樣式（暖色系）
└── tests/feature/home_test.go  # GET / 200＋關鍵字
```

**Structure Decision**: Single project；共用 `app/handlers`、`app/models`、`resources/views`，001／002／003 按 handler 與 view 子目錄切分。

## Complexity Tracking

無違規，不填。
