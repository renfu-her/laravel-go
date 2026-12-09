# Implementation Plan: 購物車與訂單

**Branch**: `003-shopping-cart` | **Date**: 2026-12-09 | **Spec**: `specs/003-shopping-cart/spec.md`

## Summary

免登入 session 購物車（`r.Session()` 存 items）＋前台菜單／購物車／結帳／成功／查詢頁＋訂單 API＋後台訂單管理（列表過濾／明細／狀態機）。建單走 `db.Transaction` 原子化；結帳 API 限流（`rate` 包或簡易計數）；到店付款無金流。

## Technical Context

**Language/Version**: Go 1.27, Laravel Go v0.3.0

**Primary Dependencies**: 框架內建（session／db.Transaction／validation／pagination）；無新增依賴

**Storage**: SQLite；`orders`＋`order_items` 表；購物車放 session（7 天以 SESSION_LIFETIME 語意＋時間戳，預設值見 spec）；菜單首版種子（Dish 加 `price`／`available`／分類）

**Testing**: `go test ./...`（加購→結帳→查單→後台改狀態全鏈；下架品阻擋；未登入打管理 API 401；限流）＋curl

**Target Platform**: Windows 本機 `:8000`

**Project Type**: Web application（single project）

**Performance Goals**: 結帳 POST 本機 < 500ms；購物車讀寫不打 DB（session only）

**Constraints**: 建單原子化；終態不可轉；電話格式驗證；後端價格為準；XSS 轉義備註顯示

**Scale/Scope**: 前台 5 頁＋公開 API 7 支＋管理 2 頁＋管理 API 3 支

## Constitution Check

空白模板無實質 gate；通過。

## Project Structure

```text
app/
├── routes/web.go               # /menu /cart /checkout /order/success /order/lookup /admin/orders*
├── routes/api.go               # /api/menu /api/cart* /api/orders /api/admin/orders*
├── handlers/cart/              # menu.go cart.go checkout.go lookup.go（session 購物車＋驗證＋建單）
├── handlers/admin/orders.go    # 列表過濾／明細／改狀態
├── models/                     # dish.go（擴 price/available）order.go（建單＋狀態機）
├── database/migrations/        # orders／order_items 表
├── resources/views/{menu,cart/checkout,order}.html＋admin/orders_*.html
└── tests/feature/cart_test.go
```

**Structure Decision**: 與 001／002 同棧；購物車狀態全放 session，訂單才進 DB；後台訂單為側欄第 12 模組。

## Complexity Tracking

無違規不填。已知決議（已實作）：購物車 session JSON 存於 web 群組，`/api/cart*`、`/api/orders*` 置於 `routes/web.go`（`api` 群組無 session）；結帳限流用 `middleware.ThrottlePerMinute(30)`；全域 JSON 回應補 `charset=utf-8`（`bootstrap/app.go` jsonCharset）。
