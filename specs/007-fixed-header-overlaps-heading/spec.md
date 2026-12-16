# Bug Specification: 非首頁第一個標題被固定 Header 蓋住

**Created**: 2026-12-16

**Status**: Fixed locally, pending server deploy

**Input**: 截圖兩張 — 購物車頁「購物車」eyebrow 被 header 切到一半；菜單頁「全部鍋物」標題上半部被 header 蓋住。使用者要求紅框位置往下移動。

## 症狀與證據

- 購物車 `/cart`：eyebrow 文字貼在 header 下緣被裁切，h2 緊貼 header。
- 菜單 `/menu`：h2 上半部被固定 header 蓋住，只剩一半字高可見。
- 首頁不受影響：hero 照片區有 `margin-top: var(--nav-h)` 自己讓位。

## 原因

- Header 是 `position: fixed`，高 `var(--nav-h)`（桌機 72px、手機 64px），不占文件流。
- commit `dfb10df`（Tighten homepage section spacing）把 `.section` 上方 padding 從 120px 改為 64px，目的是收緊首頁段落間距。
- 非首頁頁面（菜單、購物車、結帳、訂單查詢、訂單成功）的第一個 `.section` padding-top 只有 64px，比 header 高還小，標題自然被蓋住 8px 以上；eyebrow 更早暴露。

## 修復範圍

- 只修 CSS：`.wrap` 內的時間第一個 `section.section`（非首頁頁面的結構）上方 padding 加總到 `var(--nav-h) + 48px`。
- 不把 `.section` 全域 padding-top 改回去，保留 `dfb10df` 對首頁間距的決定。
- 不動任何模板 HTML，結帳／訂單查詢／訂單成功等共用 `.section` 的頁面一併受惠。

## Acceptance Scenarios

1. **Given** 開 `/menu`，**Then** 「全部鍋物」標題完整可見、不被 header 蓋住，與 header 下緣至少隔 40px。
2. **Given** 開 `/cart`，**Then** 「購物車」eyebrow 與「確認這餐吃什麼」標題完整可見。
3. **Given** 開結帳、訂單查詢、訂單成功頁，**Then** 第一個標題同樣不被蓋住。
4. **Given** 開首頁 `/`，**Then** 段落間距維持 `dfb10df` 後的緊湊版，不因本次修復變大。
5. **Given** 手機寬度 390px，**Then** 上述頁面標題仍完整可見（`--nav-h` 在手機是 64px，間距跟著變）。

## 驗證紀錄

2026-12-16 本機驗證：`go build` 成功、`go test ./...` 通過；headless Chrome 截圖確認 `/cart`（1440）、`/menu`（1440、390）三個畫面的第一個標題都完整顯示在 header 下方，不再被蓋住。待伺服器 pull 並重新部署（`SERVER_PORT=8001 ./deploy-prod.sh`）後在正式機確認。

## 正式機追蹤（2026-12-16 稍後）

使用者回報正式機購物車截圖與修復前相同（eyebrow 仍被 header 切到）。程式碼面已確認修復在 `850e8e4` 且本機截圖通過，所以正式機這張圖只可能是兩種狀態之一：

1. 伺服器尚未 pull 到 `850e8e4`（CSS 檔還是舊版）。判別：伺服器上 `grep -n "wrap > section" app/public/css/site.css` 無輸出。
2. 已部署但瀏覽器快取舊的 `site.css`。判別：伺服器檔案與 `curl http://127.0.0.1:8001/css/site.css` 都有新規則，但瀏覽器畫面仍舊。

處理順序：先跑判別指令；若是情況 1，跑 `SERVER_PORT=8001 ./deploy-prod.sh` 後 root 重裝 unit 並重啟；若是情況 2，瀏覽器硬重新整理（Ctrl+F5）即可，不用重啟服務。

### 正式機判別結果（2026-12-16 晚間）

- 伺服器 `git log` 有 `850e8e4`，磁碟上的 CSS 第 137 行就是新規則，排除情況 1。
- 服務在 8001 正常運行（`Server running at http://127.0.0.1:8001`）。
- 在伺服器上 `curl http://127.0.0.1:8001/css/site.css` grep 不到規則、`/cart` 回 400：原因是 curl 的 Host 是 `127.0.0.1`，不符合 `.env` 的 `APP_URL` 網域，被框架以 400 拒絕，與 CSS 內容無關。正確驗法要帶 Host：`curl -H "Host: huhu-demo.ai-tracks.com" http://127.0.0.1:8001/css/site.css`。
- 因此正式機若仍顯示舊版面，剩下的解釋就是瀏覽器快取舊 `site.css`，用 Ctrl+F5 或無痕視窗確認即可。

### 瀏覽器證據（2026-12-16 晚間，使用者回報）

DevTools Elements 顯示 `main#top > div.wrap > section.section`，右側 Styles 只套到 `.section { padding: 64px 0 }`（`site.css:134`），沒有 `.wrap > section.section:first-child` 這條規則。伺服器磁碟檔案第 137 行有該規則，所以瀏覽器載入的是修復前的快取 CSS。清除快取（Ctrl+F5 硬重新整理或無痕視窗）後即會套用新規則，無需再改程式或重啟服務。

### 正式機最終驗證（2026-12-16 晚間）

伺服器上帶正確 Host 驗證通過：`curl -H "Host: huhu-demo.ai-tracks.com" http://127.0.0.1:8001/css/site.css` grep 得到第 137 行新規則，`/cart` 回 200。伺服器端結案；瀏覽器端僅剩清快取（Ctrl+F5 或無痕視窗）。
