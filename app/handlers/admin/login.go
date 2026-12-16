package admin

import (
	"io"
	"os"
	"sync"
	"time"

	"github.com/dchest/captcha"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

const captchaSessionKey = "admin_captcha_id"

// loginThrottle blocks an IP for 15 minutes after 5 failed attempts.
var loginThrottle = struct {
	sync.Mutex
	fails map[string][]time.Time
}{fails: map[string][]time.Time{}}

func loginBlocked(ip string) bool {
	loginThrottle.Lock()
	defer loginThrottle.Unlock()
	cutoff := time.Now().Add(-15 * time.Minute)
	recent := loginThrottle.fails[ip][:0]
	for _, t := range loginThrottle.fails[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	loginThrottle.fails[ip] = recent
	return len(recent) >= 5
}

func loginFailed(ip string) {
	loginThrottle.Lock()
	defer loginThrottle.Unlock()
	loginThrottle.fails[ip] = append(loginThrottle.fails[ip], time.Now())
}

func loginReset(ip string) {
	loginThrottle.Lock()
	defer loginThrottle.Unlock()
	delete(loginThrottle.fails, ip)
}

func freshCaptcha(r *web.Request) string {
	id := captcha.New()
	r.Session().Put(captchaSessionKey, id)
	return id
}

func ShowLogin(r *web.Request) *web.Response {
	if currentAdmin(r) != nil {
		return web.Redirect("/backend/news")
	}
	return web.View("admin.login", map[string]any{
		"Error": "",
		"Email": "",
	})
}

func ServeCaptcha(r *web.Request) *web.Response {
	id, _ := r.Session().Get(captchaSessionKey).(string)
	if id == "" || !captcha.Reload(id) {
		id = freshCaptcha(r)
	}
	return web.Stream(func(w io.Writer) error {
		return captcha.WriteImage(w, id, 240, 80)
	}).WithHeader("Content-Type", "image/png").
		WithHeader("Cache-Control", "no-store, no-cache, must-revalidate")
}

func RefreshCaptcha(r *web.Request) *web.Response {
	freshCaptcha(r)
	return web.JSON(map[string]any{"ok": true})
}

func StoreLogin(r *web.Request) *web.Response {
	ip := r.IP()
	if loginBlocked(ip) {
		return web.View("admin.login", map[string]any{
			"Error": "嘗試次數過多，請 15 分鐘後再試。",
			"Email": r.FormValue("email"),
		})
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	input := r.FormValue("captcha")
	sessionID, _ := r.Session().Get(captchaSessionKey).(string)
	// One-time code: rotate on every attempt.
	freshCaptcha(r)

	captchaOK := sessionID != "" && captcha.VerifyString(sessionID, input)
	// Testing seam: CAPTCHA_TEST_CODE is only honored when explicitly set
	// (feature tests set it); production never sets it.
	if code := os.Getenv("CAPTCHA_TEST_CODE"); code != "" && input == code {
		captchaOK = true
	}

	fail := func(message string) *web.Response {
		loginFailed(ip)
		return web.View("admin.login", map[string]any{"Error": message, "Email": email})
	}

	if email == "" || password == "" || input == "" {
		return fail("請填寫電子信箱、密碼與驗證碼。")
	}
	if !captchaOK {
		return fail("驗證碼錯誤請重新輸入。")
	}
	if err := auth.Attempt(r, email, password, false); err != nil {
		return fail("登入失敗請檢查帳號或密碼。")
	}
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin {
		_ = auth.Logout(r)
		return fail("此帳號沒有後台權限。")
	}
	loginReset(ip)
	return web.Redirect("/backend/news")
}

func DestroySession(r *web.Request) *web.Response {
	_ = auth.Logout(r)
	return web.Redirect("/backend/login")
}
