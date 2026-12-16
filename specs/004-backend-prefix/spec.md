# Feature Specification: 後台路徑前綴 /admin → /backend

**Feature Branch**: `004-backend-prefix`

**Created**: 2026-12-09

**Status**: Draft

**Input**: User description: "/admin 改為 /backend"

## User Scenarios & Testing

### User Story 1 - 管理員改用 /backend 登入與操作後台 (Priority: P1)

管理員改用 `/backend/login` 開啟後台登入頁（同樣 logo、信箱＋密碼＋驗證碼流程），登入後所有管理頁、表單送出、fetch API 都走 `/backend/*`，側欄連結、登出、驗證碼圖亦同。

**Why this priority**: 路徑是後台唯一入口；入口搬家若有殘留舊連結，登入、驗證碼、CRUD 全部斷掉。

**Independent Test**: 只測登入流程即可驗收：開 `/backend/login` 正常、舊 `/admin/login` 不再是登入頁、未登入開 `/backend/news` 被導回 `/backend/login`。

**Acceptance Scenarios**:

1. **Given** 未登入，**When** 開啟 `/backend/login`，**Then** 看到「後台登入」表單，驗證碼圖來源為 `/backend/captcha`。
2. **Given** 未登入，**When** 直接開 `/backend/news` 或 `/backend/uploads` 或 `/backend/orders`，**Then** 被導回 `/backend/login`（看到「後台登入」）。
3. **Given** 登入頁，**When** 輸入正確帳密＋驗證碼送出，**Then** 進入 `/backend/news`（預設模組），右上顯示 Admin。
4. **Given** 已登入，**When** 開啟舊路徑 `/admin/login` 或 `/admin/news`，**Then** 不是後台頁（404，由 fallback 處理），不會誤進舊入口。

---

### User Story 2 - 後台內全部連結與操作一致走 /backend (Priority: P1)

登入後側欄 12 個模組、消息列表（搜尋、分頁、開關、上下移、刪除）、消息編輯（儲存、回列表、取消）、圖片上傳、訂單明細／改狀態，全部指向 `/backend/*`，不再有任何 `/admin/*` 殘留。

**Why this priority**: 單一殘留連結就會讓該功能 404；必須全量一致才算搬完。

**Independent Test**: 登入後逐一驗收：消息 CRUD、上傳圖片、訂單改狀態全走新路徑成功；全倉搜尋 `/admin` 只剩非 URL 殘留（view 名稱、CSS class、is_admin 欄位等）。

**Acceptance Scenarios**:

1. **Given** 已登入，**When** 在消息列表點新增／編輯／搜尋／分頁，**Then** URL 皆為 `/backend/news...` 且操作成功。
2. **Given** 已登入，**When** 切換啟用開關、上移下移、刪除消息，**Then** fetch 目標為 `/backend/news/{id}/...` 且成功。
3. **Given** 在編輯頁，**When** 上傳圖片或按更新資料，**Then** 打到 `/backend/uploads` 並導回 `/backend/news/{id}/edit?saved=1`。
4. **Given** 在訂單頁，**When** 開明細或改狀態，**Then** 路徑為 `/backend/orders...` 且成功。

### Edge Cases

- 舊書籤／外部連結打 `/admin/*`：直接 404（fallback），不做相容轉址，避免兩套入口並存。
- `is_admin` 資料欄位、view 模板名 `admin.*`、CSS 檔 `/css/admin.css`、CSS class `admin-*`：屬於內部命名，非 URL，不在此次更名範圍。
- 登入 session／captcha session key 名稱（`admin_captcha_id`）不變，不影響行為，維持現狀以縮小 diff。

## Requirements

### Functional Requirements

- **FR-001**: 後台 URL 前綴 MUST 由 `/admin` 改為 `/backend`（`routes/web.go` 的 `route.Prefix`）。
- **FR-002**: 所有服務端硬編碼導向 MUST 改為 `/backend/*`（`RequireAdmin` 未登入導向、登入成功／登出導向、消息建立／更新導向、根路徑 `/` 導向預設模組）。
- **FR-003**: 側欄模組表（`handlers/admin/admin.go` 的 `Modules`）MUST 全部改為 `/backend/*` Path。
- **FR-004**: 所有後台模板內的 URL MUST 改為 `/backend/*`（表單 `action`、連結 `href`、驗證碼 `src`、JS `fetch`、登出表單），共 7 個模板＋sidebar。
- **FR-005**: 全部 feature 測試 MUST 改走 `/backend/*`（`admin_test.go`、`cart_test.go` 內後台段落）。
- **FR-006**: 舊 `/admin/*` 路徑 MUST 不再提供服務（打到 fallback 404），不另設轉址。
- **FR-007**: 內部命名 MUST 維持不變：Go package `admin`、view 前綴 `admin.`、CSS 路徑與 class、DB `is_admin`、`CAPTCHA_TEST_CODE` 機制。

### Key Entities

- **後台路由前綴**：唯一對外變更點；其餘實體（Admin 帳號、News、Upload、Order）行為不變。

## Success Criteria

### Measurable Outcomes

- **SC-001**: `go test ./...` 全綠，且任一後台測試用舊 `/admin/*` 路徑會失敗（證明已全量搬移）。
- **SC-002**: 全倉搜尋 `/admin` 只剩 `specs/` 歷史規格文件的記載，無 `app/`、`tests/` 內的 URL 殘留。
- **SC-003**: 未登入開 `/backend/news` 看到「後台登入」；開 `/admin/news` 看不到後台登入頁（404）。
- **SC-004**: 登入→消息 CRUD→上傳→訂單改狀態全流程在 `/backend/*` 下走通（由既有 feature 測試覆蓋）。

## Assumptions

- 不做資料庫遷移、不改 view 檔名、不改靜態資源路徑，純 URL 前綴更換。
- 舊路徑不保留相容，404 即可；若日後要相容，另開規格加轉址。
