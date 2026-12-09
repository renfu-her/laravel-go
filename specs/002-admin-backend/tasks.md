# Tasks: 002-admin-backend

- [x] T1 依賴＋帳號：`go get dchest/captcha`（純 Go，驗證通過）；`chai2010/webp` 需 CGO 已降級存原檔（見 plan 偏差）；`users` 加 `is_admin` 遷移＋admin 種子（`admin@admin.com`）
- [x] T2 登入：`handlers/admin/login.go`（captcha 驗＋`auth.Attempt`＋失敗換碼）＋`views/admin/login.html`＋路由＋`Authenticate` 保護 `/admin/*`
- [x] T3 管理佈局：`views/admin/` 共用側欄（11 模組＋頂欄＋`admin.css`）＋ 9 佔位頁路由
- [x] T4 消息列表：搜尋／`r.Page` 手動分頁／啟用開關／上移下移／刪除確認＋`views/admin/news_index.html`
- [x] T5 消息編輯：表單欄位＋自製富文本工具列＋`views/admin/news_edit.html`＋SEO 頁籤佔位
- [x] T6 圖片上傳：`POST /admin/uploads`（框架 Upload API：PNG／JPG／GIF≤5MB→public disk）＋表單／內文共用＋captcha refresh API
- [x] T7 測試：登入成功／失敗／未登入導頁／CRUD／非圖片拒收＋`go build`＋開站驗收
