// Package member holds the storefront (non-admin) account flows:
// login, registration with a verification email, email verification,
// logout, and password reset.
package member

import (
	"context"
	"errors"
	"html"
	netmail "net/mail"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/models"
)

const minPasswordLen = 8

func current(r *web.Request) *models.User {
	if !auth.Check(r) {
		return nil
	}
	return models.CurrentUser(r)
}

func validEmail(email string) bool {
	addr, err := netmail.ParseAddress(email)
	return err == nil && addr.Address == email && strings.Contains(email, "@")
}

// redirectWith builds path?k=v... with proper query escaping.
func redirectWith(path string, kv ...string) *web.Response {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	if encoded := q.Encode(); encoded != "" {
		return web.Redirect(path + "?" + encoded)
	}
	return web.Redirect(path)
}

func safeNext(next string) string {
	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		return next
	}
	return ""
}

func verifyMail(link string) mail.Message {
	text := "歡迎加入呼呼鍋物！\n請點下方連結驗證你的電子信箱（60 分鐘內有效）：\n" + link + "\n\n若這不是你註冊的，請直接忽略這封信。"
	body := "<p>歡迎加入呼呼鍋物！</p><p><a href=\"" + html.EscapeString(link) + "\">點此驗證電子信箱</a>（60 分鐘內有效）</p><p>若這不是你註冊的，請直接忽略這封信。</p>"
	return mail.Message{Subject: "驗證你的電子信箱｜呼呼鍋物", Text: text, HTML: body}
}

func resetMail(link string) mail.Message {
	text := "我們收到你的密碼重設要求。\n請點下方連結設定新密碼（60 分鐘內有效）：\n" + link + "\n\n如果這不是你申請的，請忽略這封信，你的密碼不會被更改。"
	body := "<p>我們收到你的密碼重設要求。</p><p><a href=\"" + html.EscapeString(link) + "\">點此設定新密碼</a>（60 分鐘內有效）</p><p>如果這不是你申請的，請忽略這封信，你的密碼不會被更改。</p>"
	return mail.Message{Subject: "重設你的密碼｜呼呼鍋物", Text: text, HTML: body}
}

// sendVerification mails the signed verification link to user. A send
// failure is reported on r and returned so callers can show a resend hint.
func sendVerification(r *web.Request, user *models.User) error {
	err := auth.SendVerificationLinkWith[models.User](r, user, func(ctx context.Context, u *models.User, link string) error {
		return mail.To(u).Send(ctx, verifyMail(link))
	})
	if err != nil {
		r.Report(err)
	}
	return err
}

// MeAPI reports the signed-in member for the header icon. GET /api/auth/me
func MeAPI(r *web.Request) *web.Response {
	u := current(r)
	if u == nil {
		return web.JSON(map[string]any{"logged_in": false})
	}
	return web.JSON(map[string]any{
		"logged_in": true,
		"name":      u.Name,
		"email":     u.Email,
		"is_admin":  u.IsAdmin,
		"verified":  u.HasVerifiedEmail(),
	})
}

// ShowLogin renders GET /login.
func ShowLogin(r *web.Request) *web.Response {
	if u := current(r); u != nil {
		if u.IsAdmin {
			return web.Redirect("/backend/news")
		}
		return web.Redirect("/account")
	}
	return web.View("auth.login", map[string]any{
		"Error":  r.URL.Query().Get("error"),
		"Notice": r.URL.Query().Get("notice"),
		"Email":  "",
		"Next":   r.URL.Query().Get("next"),
	})
}

// StoreLogin handles POST /login.
func StoreLogin(r *web.Request) *web.Response {
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	next := safeNext(r.FormValue("next"))
	fail := func(message string) *web.Response {
		return web.View("auth.login", map[string]any{
			"Error": message, "Notice": "", "Email": email, "Next": next,
		})
	}
	if email == "" || password == "" {
		return fail("請填寫電子信箱與密碼。")
	}
	if err := auth.Attempt(r, email, password, r.FormValue("remember") != ""); err != nil {
		return fail("登入失敗，請檢查電子信箱或密碼。")
	}
	u := current(r)
	if u != nil && u.IsAdmin && next == "" {
		return web.Redirect("/backend/news")
	}
	if next != "" {
		return web.Redirect(next)
	}
	return web.Redirect("/account")
}

// DestroySession handles POST /logout.
func DestroySession(r *web.Request) *web.Response {
	_ = auth.Logout(r)
	return web.Redirect("/")
}

// ShowRegister renders GET /register.
func ShowRegister(r *web.Request) *web.Response {
	if current(r) != nil {
		return web.Redirect("/account")
	}
	return web.View("auth.register", map[string]any{
		"Error": "", "Name": "", "Email": "",
	})
}

// StoreRegister handles POST /register: create the account, mail the
// verification link, sign the member in, and land on the verify notice.
func StoreRegister(r *web.Request) *web.Response {
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirmation")

	fail := func(message string) *web.Response {
		return web.View("auth.register", map[string]any{
			"Error": message, "Name": name, "Email": email,
		})
	}
	switch {
	case name == "":
		return fail("請填寫姓名。")
	case !validEmail(email):
		return fail("電子信箱格式不正確。")
	case len(password) < minPasswordLen:
		return fail("密碼至少需要 8 碼。")
	case password != confirm:
		return fail("兩次輸入的密碼不一致。")
	}

	existing, err := models.FindUserByEmail(r, email)
	if err != nil {
		return web.Fail(err)
	}
	if existing != nil {
		return fail("這個電子信箱已經註冊，請直接登入。")
	}

	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now().UTC()
	if err := db.Table("users").Insert(r, db.Values{
		"name":       name,
		"email":      email,
		"password":   hashed,
		"is_admin":   false,
		"created_at": now,
		"updated_at": now,
	}); err != nil {
		return web.Fail(err)
	}

	user, err := models.FindUserByEmail(r, email)
	if err != nil || user == nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	// Best-effort: the account exists either way; the notice page offers
	// a resend when delivery failed.
	_ = sendVerification(r, user)
	return web.Redirect("/email/verify")
}

// ShowAccount renders GET /account.
func ShowAccount(r *web.Request) *web.Response {
	u := current(r)
	if u == nil {
		return web.Redirect("/login?next=/account")
	}
	return web.View("auth.account", map[string]any{
		"User":     u,
		"Notice":   r.URL.Query().Get("notice"),
		"Verified": u.HasVerifiedEmail(),
	})
}

// ShowVerifyNotice renders GET /email/verify.
func ShowVerifyNotice(r *web.Request) *web.Response {
	u := current(r)
	if u == nil {
		return web.Redirect("/login?next=/email/verify")
	}
	return web.View("auth.verify_notice", map[string]any{
		"User":     u,
		"Notice":   r.URL.Query().Get("notice"),
		"Error":    r.URL.Query().Get("error"),
		"Verified": u.HasVerifiedEmail(),
	})
}

// ResendVerification handles POST /email/verify (resend the link).
func ResendVerification(r *web.Request) *web.Response {
	u := current(r)
	if u == nil {
		return web.Redirect("/login?next=/email/verify")
	}
	if u.HasVerifiedEmail() {
		return web.Redirect("/account")
	}
	if err := sendVerification(r, u); err != nil {
		return redirectWith("/email/verify", "error", "驗證信寄送失敗，請稍後再按一次重新寄送。")
	}
	return redirectWith("/email/verify", "notice", "驗證信已寄出，請至信箱點驗證連結。")
}

// VerifyEmailClick handles GET /email/verify/{id}/{hash}, the signed
// link from the verification email (route name "verification.verify").
func VerifyEmailClick(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		if errors.Is(err, auth.ErrUnauthenticated) {
			return redirectWith("/login", "next", "/account", "notice", "請先登入後再點一次驗證連結。")
		}
		return web.Fail(err)
	}
	return redirectWith("/account", "notice", "電子信箱驗證完成，謝謝你！")
}

// ShowForgot renders GET /forgot-password.
func ShowForgot(r *web.Request) *web.Response {
	return web.View("auth.forgot", map[string]any{
		"Error": r.URL.Query().Get("error"), "Notice": r.URL.Query().Get("notice"), "Email": "",
	})
}

// StoreForgot handles POST /forgot-password. The response is the same
// whether or not the account exists, so it cannot probe membership.
func StoreForgot(r *web.Request) *web.Response {
	email := strings.TrimSpace(r.FormValue("email"))
	if !validEmail(email) {
		return web.View("auth.forgot", map[string]any{
			"Error": "電子信箱格式不正確。", "Notice": "", "Email": email,
		})
	}
	err := auth.SendResetLinkWith[models.User](r, email, func(ctx context.Context, u *models.User, link string) error {
		return mail.To(u).Send(ctx, resetMail(link))
	})
	if err != nil {
		r.Report(err)
		return web.View("auth.forgot", map[string]any{
			"Error": "重設信寄送失敗，請稍後再試。", "Notice": "", "Email": email,
		})
	}
	return web.View("auth.forgot", map[string]any{
		"Error": "", "Email": email,
		"Notice": "若這個電子信箱有註冊，我們已寄出重設密碼的連結，請至信箱查看。",
	})
}

// ShowReset renders GET /password/reset/{token} (route name
// "password.reset"); the emailed link carries ?email=.
func ShowReset(r *web.Request) *web.Response {
	email := r.URL.Query().Get("email")
	token := r.PathValue("token")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return redirectWith("/forgot-password", "error", "重設連結已失效，請重新申請。")
	}
	return web.View("auth.reset", map[string]any{
		"Error": "", "Email": email, "Token": token,
	})
}

// StoreReset handles POST /password/reset/{token}.
func StoreReset(r *web.Request) *web.Response {
	email := strings.TrimSpace(r.FormValue("email"))
	token := r.FormValue("token")
	if token == "" {
		token = r.PathValue("token")
	}
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirmation")
	fail := func(message string) *web.Response {
		return web.View("auth.reset", map[string]any{
			"Error": message, "Email": email, "Token": token,
		})
	}
	if len(password) < minPasswordLen {
		return fail("密碼至少需要 8 碼。")
	}
	if password != confirm {
		return fail("兩次輸入的密碼不一致。")
	}
	if _, err := auth.ResetPassword[models.User](r, email, token, password); err != nil {
		return fail("重設連結已失效，請重新申請。")
	}
	return redirectWith("/login", "notice", "密碼已重設，請用新密碼登入。")
}
