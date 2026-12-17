# Tasks: 會員登入／註冊／忘記密碼與選單 Icon (008)

## T1 SMTP mailer 與 env

- [ ] `app/mail/smtp.go`：實作 `Transport`（STARTTLS 587／TLS 465／明文其餘），`NewSMTP(env)` 從 `MAIL_*` 讀設定。
- [ ] `app/bootstrap/app.go`：`Register` hook 註冊 `app.Mailer("smtp", ...)`。
- [ ] `app/.env.example`、`app/.env.production.example`：補完整 MAIL SMTP 區塊（密碼留空）。

## T2 User model 補驗證／收件介面

- [ ] `app/models/user.go`：`HasVerifiedEmail`、`EmailForVerification`、`MailAddress`。

## T3 前台會員 handler 與路由

- [ ] `app/handlers/member/auth.go`：login、register、logout、account、verify notice/重寄、verify 點擊、forgot、reset、`/api/auth/me`。
- [ ] `app/routes/web.go`：註冊上述路由（含 name `verification.verify`、`password.reset`）。

## T4 視圖與選單 icon

- [ ] `app/resources/views/auth/*.html` 六個頁面。
- [ ] `header.html`：會員 icon＋購物車 icon/徽章＋`/api/auth/me` JS；`footer.html` 加會員連結。
- [ ] `app/public/css/site.css`：icon、徽章、表單樣式。

## T5 驗證

- [ ] `app/mail/smtp_test.go`：MIME 組裝與寄送邏輯。
- [ ] `app/tests/feature/auth_test.go`：註冊寄驗證信→點連結驗證→登入→帳戶頁→登出；忘記密碼→重設→新密碼登入；不存在 Email 不洩漏。
- [ ] `go vet ./... && go build ./... && go test ./...` 全綠；本機啟動 `/login`、`/register` 各頁手看一次。

## T6 收尾

- [ ] 回填 spec.md 驗證紀錄，commit 並 push `origin/main`（只 stage 本次檔案）。
