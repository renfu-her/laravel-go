# Feature Specification: 登入畫面直接置中

**Created**: 2026-12-18

**Status**: Implemented locally (this change)

**Input**: 截圖為正式機登入頁，標題與表單卡都貼著左側 `.wrap` 左緣，桌機寬度右半部整片空白。使用者要求「讓登入的畫面，直接置中」。此問題亦列於 `frontend-audit.md` 的 P1-1。

## 範圍

- 登入頁：eyebrow、標題與表單卡整組水平置中。
- 同步套用至同一模式的窄表單頁，避免換頁時卡片左右跳動：註冊、忘記密碼、設定新密碼、驗證信提示頁、訂單查詢。
- 不套用：我的帳戶頁（`.account-list` 資料列需要左對齊可讀性）、結帳頁與購物車頁（整寬內容）。

## 作法

- 這六頁的 `<section class="section">` 加 class `auth-center`。
- CSS：`.auth-center .section-head` 置中文字；`.auth-center .auth-box` 左右 `margin: auto`（保留 `.cardbox` 的 `margin-top: 24px`）。卡片內部表單維持左對齊（label 與輸入框不置中）。

## Acceptance Scenarios

1. **Given** 1440px 開 `/login`，**Then** 標題「歡迎回來吃鍋」與表單卡在畫面正中央（左右留白相等）。
2. **Given** 手機寬度開 `/login`，**Then** 卡片滿寬顯示、標題置中，不溢出。
3. **Given** 開註冊／忘記密碼／訂單查詢頁，**Then** 版式與登入一致置中。
4. **Given** 開 `/account`，**Then** 維持左對齊不變。

## 驗證紀錄

2026-12-18 本機驗證：`go test ./...` 全過（登入頁斷言含 `auth-center`）。Headless Chrome 截圖確認桌機 1440 與手機斷點 500 下，標題區與表單卡都置中、左右留白相等，手機卡片滿寬不溢出（500px 為 headless 版面下限，同 spec 009）。
