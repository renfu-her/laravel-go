# Plan: 會員登入／註冊／忘記密碼與選單 Icon (008)

**Spec**: [spec.md](spec.md) — 盤點結論：框架無內建 `smtp` mailer，`MAIL_MAILER=smtp` 需自註冊 transport；`auth` 已含驗證與重設流程。

## 檔案異動

| 檔案 | 內容 |
|---|---|
| `app/mail/smtp.go`（新） | `mail.Transport` 實作：`net/smtp` + STARTTLS（587）／implicit TLS（465），讀 `MAIL_HOST`、`MAIL_PORT`、`MAIL_SCHEME`、`MAIL_USERNAME`、`MAIL_PASSWORD`，寄出時組 MIME（HTML＋純文字備援、標題經 `mime.MimeEncode`）。 |
| `app/bootstrap/app.go` | `Register` hook 內 `app.Mailer("smtp", ...)` 註冊，讀 `app.Env()` 的 `MAIL_*`。 |
| `app/models/user.go` | 加 `HasVerifiedEmail()`、`EmailForVerification()`（`auth.MustVerifyEmail`）、`MailAddress()`（`mail.Recipient`），供框架驗證／重設信使用。 |
| `app/handlers/member/auth.go`（新） | 前台會員 handler：login 顯示／提交、`auth.MeAPI`、register 顯示／提交（建帳＋寄驗證信＋自動登入）、logout、`/account`、驗證提示頁與重寄、忘記密碼／重設密碼。寄信用 `auth.SendVerificationLinkWith`／`auth.SendResetLinkWith` ＋ `mail.To(...).Send` 自訂中文信件。 |
| `app/routes/web.go` | 加 `/login`、`/register`、`/logout`、`/account`、`/email/verify`、`/email/verify/{id}/{hash}`（name `verification.verify`）、`/forgot-password`、`/password/reset/{token}`（name `password.reset`）、`GET /api/auth/me`。後台登入 route name 保持 `login` 不動（新路由用路徑，不搶 name）。 |
| `app/resources/views/shared/header.html` | 會員 icon 連結（人形 SVG，`data-member-link`／`data-member-name`）＋購物車 icon＋徽章；JS 多打 `/api/auth/me` 更新會員狀態。手機展開選單同樣看得到（拿掉該連結的 `nav-hide-m`）。 |
| `app/resources/views/shared/footer.html` | 頁尾加會員登入／帳戶連結。 |
| `app/resources/views/auth/*.html`（新） | `login.html`、`register.html`、`account.html`、`verify_notice.html`、`forgot.html`、`reset.html`，共用 `site.css` 與既有表單樣式。 |
| `app/public/css/site.css` | icon 按鈕、購物車徽章、會員表單頁樣式。 |
| `app/.env.example`、`app/.env.production.example` | MAIL 區塊改為完整 SMTP 範例（`MAIL_MAILER=smtp`、Mailtrap host、587、scheme smtp、username `api`、密碼留空、from `no-reply@ai-tracks.com`），並註明本機可改 `log`。 |
| `app/tests/feature/auth_test.go`（新） | 註冊（驗證信有寄到 fake transport）、點驗證連結、登入錯誤、登入／登出、忘記密碼全流程、未登入進 `/account` 導去 `/login`。 |

## 關鍵取捨

- **同步寄信不用 queue**：註冊與重設流程直接 `Send`，正式機不必額外跑 queue worker；代價是該請求多一次 SMTP 往返（可接受）。
- **驗證信不硬擋**：未驗證會員可正常登入、購物、結帳，`/account` 顯示狀態並提供重寄。這與「註冊會有 Email 寄送」一致，但不把新會員卡在結帳頁。
- **選單會員狀態走 `/api/auth/me`**：header 是共用 template，但各頁 handler 傳的 data 形狀不同（map／struct），用既有 cart count 的 JS 模式更新最不侵入。
- **前台登入不用 `auth.Authenticate` middleware**：該 middleware 未登入會導到名為 `login` 的 route（目前是後台登入），會誤導會員。`/account` 等頁在 handler 內自行檢查並導 `/login`。`verification.verify` route 則需要已登入（`auth.VerifyEmail` 會檢查），未登入點信件連結會先被導去登入，登入後再點一次即可（在頁面明示）。

## 驗證

- `go vet ./...`、`go build ./...`、`go test ./...` 全綠。
- SMTP transport 以本機 fake SMTP server 測一次寄送（`app/mail/smtp_test.go` 用 `net` 假伺服器吃下 MAIL FROM／RCPT／DATA 或直接測 MIME 組裝）。

## 回滾

純新增路由與檔案；還原 `MAIL_MAILER=log` 即可停用真寄信，無 DB migration（沿用既有 `users` 表）。
