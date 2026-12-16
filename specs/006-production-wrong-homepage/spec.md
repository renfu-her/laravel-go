# Bug Specification: 正式機首頁顯示 Laravel 預設歡迎頁

**Created**: 2026-12-16

**Status**: Fix in progress

**Input**: 截圖 — 連上 `https://huhu-demo.ai-tracks.com` 直接看到 PHP Laravel 13.44.1 預設歡迎頁（「Let's get started」)，不是呼呼鍋物首頁。

## 症狀與證據

- 網域首頁回的是 PHP Laravel 預設歡迎頁，跟本專案的 Go 程式無關；程式本身在本機與 `127.0.0.1:8000` 都正常回呼呼鍋物首頁。
- 依 [deploy/huhu-demo.conf](/D:/www/laravel-go/deploy/huhu-demo.conf) 的既有警告：網站根目錄若留著 CloudPanel 放的 `index.html`，`try_files` 會先攔截首頁，請求到不了 Go 程式。

## 原因評估

| 假設 | 可能性 | 判定方式 |
|---|---|---|
| H1 網站根目錄有 CloudPanel 預設 `index.html`／`index.php`，nginx 先回靜態／PHP 頁 | 高 | `ls ~/htdocs/huhu-demo.ai-tracks.com/index.*` 有檔案即成立 |
| H2 CloudPanel 站台型別不是 Reverse Proxy，或 proxy URL 不是 `http://127.0.0.1:8000` | 中 | 看面板設定；看 access log 有沒有 proxy 到 8000 |
| H3 Go 服務沒起來或監聽錯 port | 低 | 沒起來會是 nginx 502，不會是 Laravel 歡迎頁；`curl 127.0.0.1:8000/up` 可排除 |

H1 與 H2 都成立時要一起修；H3 用一行指令排除。

## 修復範圍

- `deploy-prod.sh`：部署時主動移除專案根目錄（= CloudPanel 網站根目錄）的預設 `index.html`／`index.php`，並印出已移除的訊息，之後每次部署都不再復發。
- 伺服器現場（不在 repo 內）：刪掉根目錄殘留的預設檔案；在 CloudPanel 確認 Reverse Proxy 的 Url 是 `http://127.0.0.1:8000`，客製指令區有 `client_max_body_size 10m;`，存檔後 nginx 會自動 reload。
- 不在範圍內：Go 程式碼、CloudPanel 的 nginx 主設定、PHP 站台本身。

## Acceptance Scenarios

1. **Given** Go 服務在 `127.0.0.1:8000` 正常，**When** 在伺服器打 `curl -s http://127.0.0.1:8000/ | head`，**Then** 回呼呼鍋物首頁 HTML（含「呼呼鍋物」)。
2. **Given** 根目錄預設檔案已移除、Reverse Proxy 設定正確，**When** 用瀏覽器開 `https://huhu-demo.ai-tracks.com/`，**Then** 看到呼呼鍋物首頁，不再是 Laravel 歡迎頁。
3. **Given** 網域首頁正常，**When** 開 `/menu` 與 `/backend/login`，**Then** 都回本專案頁面，不經由預設 PHP 頁。
4. **Given** 之後再跑一次 `./deploy-prod.sh`，**When** CloudPanel 或其他工具在根目錄留下 `index.html`，**Then** script 會移除它並在 log 印出，不需人工再刪。
5. **Given** 部署完成，**When** 打 `curl -fsS http://127.0.0.1:8000/up`，**Then** 健康檢查通過。

## 驗證紀錄

待伺服器現場修完後補上：根目錄 `ls index.*` 結果、兩個 curl 的首行輸出、瀏覽器首頁結果。
