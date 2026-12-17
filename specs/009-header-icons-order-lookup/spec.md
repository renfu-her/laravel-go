# Bug Specification: 選單缺少會員與購物車 icon（改版前截圖）、訂單查詢頁版面

**Created**: 2026-12-17

**Status**: Fixed locally, pending server deploy

**Input**: 截圖為正式機首頁選單列：只有文字「購物車 (0)」，沒有會員登入 icon，也沒有購物車 icon。使用者要求購物車改成 icon，並說訂單查詢可參考 olive-mattress（恩比居家）的會員頁 `https://olive-mattress.codeartisanstudio.com/member`。

## 參考站盤點（2026-12-17 實際抓取）

- olive 的 `/member` 未登入時導到會員登入頁：頁面是置中的窄表單卡（eyebrow「MEMBER」、標題、說明文字、欄位、全寬送出按鈕，下方放忘記密碼／註冊連結）。
- olive 表頭右側是 icon-only 按鈕（搜尋、會員、購物車），沒有文字標籤，購物車用 icon 表示；手機版 icon 也常駐在表頭，不收進選單。
- 本站不照抄商品內容，只借版面：icon-only 表頭按鈕與置中窄卡表單。

## 症狀與原因

1. **截圖是改版前畫面**：spec 008（`ba8b05a`）已把選單改成「icon＋文字」，但正式機尚未部署，線上仍是舊版的文字「購物車 (0)」、且完全沒有會員入口。這與 spec 007 的正式機追蹤情形相同——先確認伺服器有 pull 到新版，再談畫面。
2. **008 版 icon 不夠明確**：會員與購物車的 icon 與文字一起放在主選單裡。手機寬度（≤639px）時主選單預設隱藏，icon 只能從漢堡選單進去；桌機上購物車仍顯示文字「購物車」加一個「0」徽章，使用者要求改成純 icon。
3. **訂單查詢頁版面可再收斂**：現行是整寬卡片加左對齊按鈕，與會員頁（窄卡、全寬按鈕、有說明文字）的風格不一致。

## 修復範圍

- 表頭：會員與購物車移出可收合選單，改成常駐的 icon-only 按鈕（44px 觸控區），放在「線上點餐」按鈕左側，桌機與手機都看得到。購物車 icon 右上加數量徽章，數量為 0 時不顯示徽章。會員 icon 未登入連 `/login`；已登入（JS 打 `/api/auth/me`）連 `/account`，icon 轉為強調色並以 `title`／`aria-label` 顯示名字——不再顯示文字名字，狀態靠 icon 顏色與連結目的地表示。
- 保留無障礙標籤：每個 icon 連結都有 `aria-label` 與 sr-only 文字。
- 訂單查詢頁：改成 olive 會員頁式窄卡——eyebrow、標題、說明文字「輸入訂單編號與訂購時留的電話…」、欄位、全寬「查詢」按鈕；查無訂單的訊息與結果表格維持原行為（API 與 JS 邏輯不變）。
- 不動後台、結帳、購物車內容邏輯；`/api/cart/count` 與 `/api/auth/me` 契約不變，只改徽章的顯隱。

## Acceptance Scenarios

1. **Given** 任意寬度開啟前台頁，**Then** 表頭右側看得到會員 icon 與購物車 icon（不需先開漢堡選單），購物車不再有文字「購物車 (0)」。
2. **Given** 購物車有商品，**Then** 購物車 icon 顯示數量徽章；清空後徽章消失。
3. **Given** 未登入點會員 icon，**Then** 到 `/login`；已登入點會員 icon，**Then** 到 `/account` 且 icon 為強調色。
4. **Given** 手機寬度 390px，**Then** 會員與購物車 icon 都還在表頭可點，漢堡選單仍可開。
5. **Given** 開 `/order/lookup`，**Then** 是窄卡版面含說明文字與全寬查詢按鈕；輸入正確訂單編號與電話查得到狀態，查無時顯示原訊息。

## 驗證紀錄

2026-12-17 本機驗證：

- `go vet ./...`、`go test ./...` 全過（含 spec 008 的會員流程測試，header 斷言已更新為 `header-icons`／`header-icon-btn`，訂單查詢頁斷言窄卡與說明文字）。
- Headless Chrome 截圖（本機 server `http://localhost:18099`）：桌機 1440 首頁與 `/order/lookup` 都顯示會員＋購物車 icon、無「購物車 (0)」文字，訂單查詢是窄卡加全寬查詢按鈕（電話欄位已一併納入全寬 input 規則）。
- 手機版：Chrome headless 的 `--window-size=390` 仍以 500px 版面寬度渲染再裁切（390 截圖會切掉右側，是工具下限不是網站溢出；500px 截圖在同一 ≤639px 手機斷點下完整顯示會員 icon、購物車 icon 與漢堡按鈕，無橫向溢出）。

## 正式機追蹤

截圖顯示的舊選單代表正式機還沒部署 `ba8b05a`（請在伺服器上 `git log --oneline -1` 確認 head 是否為 `ba8b05a` 或更新）。部署請照既有流程：pull 後 `SERVER_PORT=8001 ./deploy-prod.sh`，再開無痕視窗確認新表頭（排除 `site.css` 快取，就像 spec 007 的結案方式）。
