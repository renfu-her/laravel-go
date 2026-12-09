# Implementation Plan: 後台管理（登入＋最新消息＋圖片上傳）

**Branch**: `002-admin-backend` | **Date**: 2026-12-09 | **Spec**: `specs/002-admin-backend/spec.md`

## Summary

`/admin` 後台：captcha 登入（`dchest/captcha` 純 Go）＋框架 `auth.Attempt`／`User`（加 `is_admin`）；最新消息 CRUD（列表搜尋／分頁 `r.Page`／啟用開關／上下排序／刪除確認）；編輯表單（自製 contenteditable 工具列＋圖片上傳轉 WebP `chai2010/webp` 純 Go，存 public disk `/storage`）；其餘 9 模組佔位頁。

## Technical Context

**Language/Version**: Go 1.27, Laravel Go v0.3.0

**Primary Dependencies**: 新增 `github.com/dchest/captcha`（驗證碼圖）、`github.com/chai2010/webp`（轉 WebP，純 Go；若實測需 CGO 則改存原檔並記錄偏差）；富文本自製（contenteditable＋execCommand，不引前端依賴）

**Storage**: SQLite（同 001）；`storage/app/public/uploads`（public disk）存 WebP；`users` 加 `is_admin`＋admin 種子

**Testing**: `go test ./...`（登入成功／失敗、未登入導登入頁、CRUD、非圖片拒收）＋curl

**Target Platform**: Windows 本機 `:8000`

**Project Type**: Web application（single project）

**Performance Goals**: 上傳單檔 ≤5MB；列表頁 TTFB 本機 < 500ms

**Constraints**: 密碼雜湊儲存；驗證碼一次性；管理 API 未登入 401；XSS 過濾內文 HTML（白名單標籤）

**Scale/Scope**: 登入 1 頁＋消息列表／編輯 2 頁＋上傳 API 2 支＋9 佔位頁

## Constitution Check

空白模板無實質 gate；通過（單專案、直接 DB、失敗不覆蓋舊圖）。

## Project Structure

```text
app/
├── routes/web.go               # /admin/login /admin/logout /admin/*（Authenticate 保護）
├── routes/api.go               # POST /api/admin/captcha/refresh, POST /api/admin/uploads
├── handlers/admin/             # login.go（Attempt＋captcha 驗）、news.go（CRUD＋排序＋開關）、upload.go（轉WebP）
├── models/news.go              # News CRUD＋搜尋＋分頁（沿用 001 model 擴方法）
├── resources/views/admin/      # login.html layout.html news_index.html news_edit.html placeholder.html
├── public/css/admin.css
└── tests/feature/admin_test.go
```

**Structure Decision**: 與 001 同棧同目錄；管理 view 獨立 `admin/` 佈局（側欄 11 模組＋頂欄）。

## Complexity Tracking

無違規不填。已知偏差（已實作）：`chai2010/webp` 需 CGO（libwebp），本機無 C 編譯器，圖片上傳改存原檔（PNG／JPG／GIF、保留原尺寸）；`webpEnabled` 常數保留，待有 CGO 工具鏈再啟用轉換。另：管理 JSON 端點置於 web 路由（session 需求），`api` 群組維持無狀態。
