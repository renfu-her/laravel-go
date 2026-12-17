# Feature Specification: 會員登入／註冊／忘記密碼與選單 Icon

**Created**: 2026-12-17

**Status**: Implemented locally (this change)

**Input**: 截圖為購物車頁選單列。使用者要求：選單增加會員與購物車 icon；登入、註冊、忘記密碼；註冊要寄 Email；確認 `.env` 是否要寫使用者給的 Mailtrap SMTP 設定（`MAIL_MAILER=smtp`、`live.smtp.mailtrap.io:587`、`MAIL_FROM_ADDRESS="no-reply@ai-tracks.com"`）。

## 盤點結論（寫程式前已確認）

- 前台頁面共用 `resources/views/shared/header.html`，現有購物車是文字連結「購物車 (0)」，計數靠 JS 呼叫 `GET /api/cart/count` 更新。
- 後台已有登入（`/backend/login`，含驗證碼），會員前台登入是另一條路，兩者共用同一 `users` 表與 session；`users.is_admin` 區分權限，非管理員會員不可進後台（既有 `RequireAdmin` 已擋）。
- 框架 `go.laravel.com v0.3.0` 內建 mailer 只有 `log`、`resend`、`ses`、`failover`，**沒有 `smtp`**，直接把 `MAIL_MAILER=smtp` 寫進 `.env` 會讓啟動失敗（`mail.New` 找不到名為 smtp 的 mailer）。解法：用 `laravel.Options.Register` 的 `app.Mailer("smtp", ...)` 註冊自訂 SMTP transport，從 env 讀 `MAIL_HOST`／`MAIL_PORT`／`MAIL_SCHEME`／`MAIL_USERNAME`／`MAIL_PASSWORD`，這樣使用者給的設定就能直接用。
- 框架 `auth` 已提供密碼重置（`SendResetLinkWith`／`ResetPassword`，token 存 cache、60 分鐘、可重用檢查）與信箱驗證（`SendVerificationLinkWith`／`VerifyEmail`，簽名連結、`verification.verify` 路由），不需要自刻 token。

## 範圍

- 選單：會員 icon（人形 SVG）連到會員登入／帳戶頁；購物車改為圖示＋數量徽章。未登入顯示「會員」，已登入顯示名字並連到 `/account`。狀態由 `GET /api/auth/me` 供 header JS 更新（與既有 `/api/cart/count` 同一模式，避免改每個 handler 的 template data）。
- 註冊 `POST /register`：姓名、Email、密碼（至少 8 碼，含確認欄）；Email 重複或格式錯誤回表單錯誤。建立 `is_admin=false` 帳號後**寄驗證信**、自動登入、導到 `/email/verify` 提示頁（可重寄）。
- 信箱驗證：`GET /email/verify/{id}/{hash}`（route name `verification.verify`，簽名連結 60 分鐘）點了標記 `email_verified_at` 並導到 `/account` 顯示已驗證。未驗證者仍可登入與購物，驗證只影響帳戶頁提示（不硬擋結帳，避免客訴）。
- 登入 `POST /login`：Email＋密碼，不加驗證碼（前台輕量、靠 `auth.Attempt`；失敗訊息不洩漏帳號是否存在）。登入成功導 `intended` 或 `/account`；管理員登入前台後導 `/backend/news`。
- 登出 `POST /logout`：導回首頁。選單帳戶區提供登出表單。
- 忘記密碼：`GET /forgot-password` 填 Email → `POST` 寄重設信（不存在的 Email 也回同樣成功訊息，不洩漏）；`GET /password/reset/{token}?email=`（route name `password.reset`）→ `POST` 設新密碼，成功後不自動登入，導回 `/login` 提示重登。
- Email 寄送：預設同步 `Send`（註冊／驗證／重設流程中直接寄），不用 queue，避免正式機沒跑 worker 時信件卡住；寄信失敗時流程照走、頁面顯示「寄送失敗，請稍後重寄」（重設才例外：失敗回表單錯誤，因為 token 已被框架清除可重試）。
- `.env`：`.env.example` 與 `.env.production.example` 補上完整的 `MAIL_*` SMTP 區塊（`MAIL_MAILER=smtp` + Mailtrap 範例值，密碼留空）。本機 `.env` 不改（維持 `log`，避免沒填密碼就寄不出信）。

## 不做（本次範圍外）

- 不加驗證碼給前台登入／註冊（後台維持原驗證碼）。
- 不強制驗證信箱才能結帳；不做第三方登入（LINE／Google）。
- 不改後台 `/backend/login` 行為。
- 正式機 `.env` 的 `MAIL_PASSWORD` 由使用者部署時填，本次不寫入任何真實密碼到 repo。

## Acceptance Scenarios

1. **Given** 未登入訪客在任意前台頁，**Then** 選單有會員 icon（連 `/login`）與購物車 icon（連 `/cart`，徽章顯示數量）。
2. **Given** 訪客註冊成功，**Then** 寄出一封驗證信到該 Email，畫面顯示「請至信箱點驗證連結」，選單會員 icon 顯示其名字。
3. **Given** 使用者點驗證信連結，**Then** `email_verified_at` 被寫入，帳戶頁顯示已驗證。
4. **Given** 已註冊會員輸入正確 Email／密碼登入，**Then** 進 `/account`；密碼錯誤留在登入頁顯示錯誤。
5. **Given** 訪客在忘記密碼頁填已註冊 Email，**Then** 收到重設信；點連結設新密碼後，用新密碼可登入、舊密碼不行。
6. **Given** 訪客對不存在的 Email 按忘記密碼，**Then** 頁面顯示與成功相同訊息，且不寄信。
7. **Given** `.env` 設 `MAIL_MAILER=smtp` 與 Mailtrap 帳密，**Then** 應用可啟動，三種信件（驗證、重設）都經 SMTP 寄出；未設時（`log`）維持只寫 log。

## 驗證紀錄

2026-12-17 本機驗證全過：

- `go vet ./...`、`go build ./...` 成功；`go test ./...` 全綠（含既有 cart／admin／checkout 測試）。
- 新增 `app/tests/feature/auth_test.go`：註冊被拒（短密碼、不寄信）→註冊成功寄驗證信→點簽名連結驗證→登入失敗／成功→登出；忘記密碼對未知 Email 不寄信且訊息相同→已知 Email 寄重設信→換密碼→舊密碼失效、新密碼可登入、token 重放無效；`/login`、`/register`、`/forgot-password` 與選單 icon 都渲染。
- 新增 `app/mail/smtp_test.go`：假 SMTP server 實收一封信，信封與 MIME（multipart、base64 內含驗證連結）正確；未設定 host 時回錯誤。
- 實際boot 驗證：`MAIL_MAILER=smtp MAIL_HOST=127.0.0.1 SERVER_PORT=18099 go run . serve`，`GET /up` 回 200，證明註冊 `"smtp"` mailer 後啟動不失敗。

正式機部署時注意：`.env` 改用 `.env.production.example` 的 MAIL 區塊並填 `MAIL_PASSWORD`（Mailtrap 密碼，不要 commit）；不填密碼改 `MAIL_MAILER=log` 僅寫 log。
