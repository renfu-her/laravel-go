# Bug Specification: 後台消息編輯頁圖片破圖，看起來「沒有上傳東西」

**Created**: 2026-12-18

**Status**: Fixed locally, pending server deploy

**Input**: 截圖為後台「編輯最新消息」頁，消息圖片欄位顯示破圖 icon 與 `消息圖片預覽` 文字，檔案選擇器顯示「未選擇任何檔案」。使用者反映「這個好像沒有上傳東西」。

## 症狀與證據

- 破圖位在 `admin/news_edit.html:70`：`{{if .Image}}<img id="imgPreview" src="{{.Image}}" ...>` 直接把資料庫存的值當 `src`。
- 種子資料的消息圖片是 `news/fried-dough.jpg`、`news/sesame-chicken.jpg` 等假路徑（`database/seeders/seeders.go`），這些檔案不存在（`app/public/news/` 目錄不存在）。相對路徑在後台頁面 `/backend/news/{id}/edit` 下還會被解析成更深的錯誤網址，必然 404 破圖。
- 「未選擇任何檔案」是瀏覽器 file input 的正常狀態：已存的圖片在 hidden input（`#imgUrl`），file input 本來就無法預填，看起來像沒上傳，但其實存的值是假路徑。
- 上傳功能本身正常：`POST /backend/uploads` 把檔案存到 public disk 並回 `/storage/uploads/...` 網址（已有測試 `TestAdminUploadAcceptsImages` 與本機實際檔案佐證）。

## 原因

鍋物 dish 圖片早已有替身圖邏輯（`models/photo.go` 的 `DishImageURL`：真實圖片才用存的值，假路徑輪替 Wikimedia 替身照片），但消息圖片沒有對應的 `NewsImageURL`，後台列表縮圖與編輯預覽都直接吃假路徑。

## 修復範圍

- `models/photo.go`：新增 `NewsImageURL(img, id)`，比照 `DishImageURL` 的真實圖片判定（絕對路徑、http、uploads/、storage/ 開頭才算真），其餘輪替同一組替身照片，以消息 ID 取模保證同一筆在列表與編輯頁看到同一張。
- 後台列表縮圖與編輯預覽改用解析後的網址；hidden input 仍保留原始存值，使用者沒換圖存檔不會改掉資料庫的值。
- 預覽圖加上 `onerror` 提示：以後若存的圖真的遺失，顯示「圖片讀不到，請重新上傳」而不是破圖 icon。
- 不動上傳流程、不動前台（首頁消息列不顯示圖片）。

## Acceptance Scenarios

1. **Given** 開任一種子消息的編輯頁，**Then** 圖片預覽顯示鍋物照片（替身圖），不再破圖。
2. **Given** 開後台消息列表，**Then** 種子消息的縮圖顯示照片而非破圖；真正沒圖的消息仍顯示「無圖片」。
3. **Given** 在編輯頁重新上傳圖片並存檔，**Then** 預覽與列表顯示上傳的圖（`/storage/uploads/...` 原樣使用）。
4. **Given** 存的圖片網址遺失，**Then** 預覽區隱藏破圖並提示「圖片讀不到，請重新上傳」。

## 驗證紀錄

2026-12-18 本機驗證：`go vet ./...`、`go test ./...` 全過。新增 `TestAdminNewsSeededImagePreview`：種子消息（`news/fried-dough.jpg` 假路徑）編輯頁預覽 `src` 為 `/img/photo-…` 替身圖、hidden input 仍是原始假路徑；列表縮圖同樣為替身圖。替身照片檔案本身已在菜單頁截圖驗證可正常顯示（spec 009／稽核截圖）。未另截後台編輯頁畫面，因為 headless 無法走後台登入驗證碼流程，改以 feature test 對實際回應 HTML 斷言。
