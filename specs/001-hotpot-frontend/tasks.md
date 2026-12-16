# Tasks: 001-hotpot-frontend

- [x] T1 切 SQLite：`app/.env` DATABASE_URL 改 `sqlite:storage/database.sqlite`；`bootstrap/app.go` Drivers 換 `sqlite.Driver`；`go mod tidy`；`laravel migrate` 本機驗證
- [x] T2 建表遷移：dishes／news／stores／testimonials（含 price／available／sort／enabled 等欄）
- [x] T3 models：`dish.go news.go store.go testimonial.go`（`db.Table` 查詢＋Enabled＋OrderBy Sort）
- [x] T4 種子：4 鍋物／4 消息／7 分店／3 好評（截圖中文內容）
- [x] T5 共用佈局 `views/layout.html`＋`public/css/site.css`（RWD 375／1440、暖色系）
- [x] T6 首頁 `views/home.html` 9 區塊＋好評輪播 JS＋`handlers/home/show.go`＋路由 `/`
- [x] T7 測試 `tests/feature/home_test.go`（200＋「呼呼鍋物」「紅蝦干貝」「林口仁愛」關鍵字）＋`go build`＋開站 curl
