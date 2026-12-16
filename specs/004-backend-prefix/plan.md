# Implementation Plan: 後台路徑前綴 /admin → /backend

**Branch**: `004-backend-prefix` | **Date**: 2026-12-09 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/004-backend-prefix/spec.md`

## Summary

純 URL 前綴更換：`app/routes/web.go` 的 `route.Prefix("/admin")` 改為 `/backend`，同步改掉服務端所有硬編碼 `/admin/*` 導向、`Modules` 表、7 個後台模板＋sidebar 內的 URL、兩份 feature 測試。內部命名（package `admin`、view 名 `admin.*`、`/css/admin.css`、`is_admin`）刻意不動，把 diff 收斂到 URL 層。舊路徑不做轉址，打到既有 fallback 404。

## Technical Context

**Language/Version**: Go 1.27（Laravel Go，server-rendered views）

**Primary Dependencies**: Laravel Go（routing `route.Prefix`＋`Group`、webtest/laraveltest feature 測試）

**Storage**: N/A（無 schema 變更）

**Testing**: `go test ./...`（`app/tests/feature/admin_test.go`、`cart_test.go` 即既有覆蓋）

**Target Platform**: 本機 Laravel Go dev server

**Project Type**: Web application（單專案：`app/`＋`specs/`）

**Performance Goals**: N/A（路徑字串替換，無效能影響）

**Constraints**: 舊 `/admin/*` 不保留相容，直接 404；不改 view 名、靜態資源路徑、DB 欄位

**Scale/Scope**: 約 13 檔：1 路由＋2 handler（admin.go、login.go、news.go）＋7 模板＋2 測試＋README（若提及後台路徑）

## Constitution Check

GATE: 模板 constitution 尚未實質化（全為佔位符），無可執行的門檻。本變更為純字串前綴替換，無新依賴、無資料變更、無安全模型變更（`RequireAdmin` 邏輯不動，只換導向目標）。

## Project Structure

### Documentation (this feature)

```text
specs/004-backend-prefix/
├── spec.md               # 功能規格（路徑更名範圍與驗收）
├── plan.md               # 本文件
└── tasks.md              # 執行任務（下一步產出）
```

### Source Code (repository root)

```text
app/
├── routes/
│   └── web.go                        # Prefix("/admin") → Prefix("/backend")
├── handlers/admin/                   # package 名不變，只換 URL 字串
│   ├── admin.go                      # Modules Path＋RequireAdmin 導向
│   ├── login.go                      # 登入成功／登出／已登入導向
│   └── news.go                       # 建立／更新後導向
├── resources/views/admin/            # 目錄與 view 名不變，只換模板內 URL
│   ├── login.html / news_index.html / news_edit.html
│   ├── orders_index.html / orders_show.html
│   ├── placeholder.html / uploads.html / sidebar.html
└── tests/feature/
    ├── admin_test.go                 # 全部 /admin → /backend
    └── cart_test.go                  # 後台段落 /admin → /backend
```

**Structure Decision**: 單專案既有結構，不新增目錄。刻意保留 `handlers/admin`、`views/admin`、`admin.*` view 名、`admin.css` 等內部命名，只改對外 URL，避免無謂搬檔。

## Complexity Tracking

無違規需要辯護。本變更刻意選擇最小 diff（不搬內部命名），rejected 的替代方案是連 package／view 目錄一起改名，那會擴大 diff 且不改變任何對外行為。
