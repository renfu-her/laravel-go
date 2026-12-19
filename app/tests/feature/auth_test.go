package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/tests"
)

var linkRe = map[string]*regexp.Regexp{
	"verify": regexp.MustCompile(`https?://\S+/email/verify/\S+`),
	"reset":  regexp.MustCompile(`https?://\S+/password/reset/\S+`),
}

func findLink(t *testing.T, sent *mailtest.Fake, kind, subjectPart string) string {
	t.Helper()
	for _, e := range sent.Emails() {
		if strings.Contains(e.Subject, subjectPart) {
			if m := linkRe[kind].FindString(e.Text); m != "" {
				return m
			}
		}
	}
	t.Fatalf("no %s email with subject %q containing a link; sent=%d", kind, subjectPart, len(sent.Emails()))
	return ""
}

func relativeLink(t *testing.T, full string) string {
	t.Helper()
	u, err := url.Parse(full)
	if err != nil {
		t.Fatal(err)
	}
	return u.RequestURI()
}

func TestMemberRegisterVerifyLoginLogout(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)

	// Guest account page goes to login; guest me is logged out.
	guest := client.NewBrowser()
	guest.Get("/account").AssertOK().AssertSee("會員登入")
	guest.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("logged_in", false)

	// Short password is rejected and no mail is sent.
	client.Post("/register", url.Values{
		"name": {"王小明"}, "email": {"ming@example.com"},
		"password": {"short"}, "password_confirmation": {"short"},
	}).AssertOK().AssertSee("密碼至少需要 8 碼")
	if n := len(sent.Emails()); n != 0 {
		t.Fatalf("want no mail after rejected register, got %d", n)
	}

	// Register succeeds, sends a verification email, lands on the notice.
	client.Post("/register", url.Values{
		"name": {"王小明"}, "email": {"ming@example.com"},
		"password": {"secret123"}, "password_confirmation": {"secret123"},
	}).AssertOK().AssertSee("去信箱點那封驗證信")
	if n := len(sent.Emails()); n != 1 {
		t.Fatalf("want 1 verification email, got %d", n)
	}
	client.GetJSON("/api/auth/me").AssertOK().
		AssertJSONPath("logged_in", true).
		AssertJSONPath("name", "王小明").
		AssertJSONPath("verified", false)

	// Duplicate registration is rejected on a fresh browser.
	other := client.NewBrowser()
	other.Post("/register", url.Values{
		"name": {"王小明"}, "email": {"ming@example.com"},
		"password": {"secret123"}, "password_confirmation": {"secret123"},
	}).AssertOK().AssertSee("已經註冊")

	// Clicking the emailed signed link verifies the address.
	link := findLink(t, sent, "verify", "驗證")
	client.Get(relativeLink(t, link)).AssertOK().
		AssertSee("電子信箱驗證完成").
		AssertSee("已驗證")
	client.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("verified", true)

	// Logout, wrong password, then correct login.
	client.Post("/logout", url.Values{}).AssertOK()
	client.GetJSON("/api/auth/me").AssertOK().AssertJSONPath("logged_in", false)
	client.Post("/login", url.Values{
		"email": {"ming@example.com"}, "password": {"wrongpass"},
	}).AssertOK().AssertSee("登入失敗")
	client.Post("/login", url.Values{
		"email": {"ming@example.com"}, "password": {"secret123"},
	}).AssertOK().AssertSee("ming@example.com")
}

func TestMemberForgotPasswordFlow(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)

	client.Post("/register", url.Values{
		"name": {"王小明"}, "email": {"ming@example.com"},
		"password": {"secret123"}, "password_confirmation": {"secret123"},
	}).AssertOK()
	client.Post("/logout", url.Values{}).AssertOK()

	// Unknown email: same notice, no mail sent.
	before := len(sent.Emails())
	client.Post("/forgot-password", url.Values{
		"email": {"nobody@example.com"},
	}).AssertOK().AssertSee("若這個電子信箱有註冊")
	if n := len(sent.Emails()); n != before {
		t.Fatalf("unknown email must not send mail: before=%d after=%d", before, n)
	}

	// Known email: reset mail arrives; set a new password through it.
	client.Post("/forgot-password", url.Values{
		"email": {"ming@example.com"},
	}).AssertOK().AssertSee("若這個電子信箱有註冊")
	link := findLink(t, sent, "reset", "重設")
	resetURL := relativeLink(t, link)

	client.Get(resetURL).AssertOK().AssertSee("換一組新密碼")
	u, _ := url.Parse(resetURL)
	token := strings.TrimPrefix(u.Path, "/password/reset/")
	client.Post("/password/reset/"+token, url.Values{
		"email":    {"ming@example.com"},
		"password": {"newsecret9"}, "password_confirmation": {"newsecret9"},
	}).AssertOK().AssertSee("密碼已重設")

	// Old password fails, new password logs in.
	anon := client.NewBrowser()
	anon.Post("/login", url.Values{
		"email": {"ming@example.com"}, "password": {"secret123"},
	}).AssertOK().AssertSee("登入失敗")
	anon.Post("/login", url.Values{
		"email": {"ming@example.com"}, "password": {"newsecret9"},
	}).AssertOK().AssertSee("ming@example.com")

	// The reset token is one-time: replaying it must not work.
	client.Get(resetURL).AssertOK().AssertDontSee("換一組新密碼")
}

func TestMemberPagesRender(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertOK().AssertSee("會員登入").AssertSee("忘記密碼").AssertSee("auth-center")
	client.Get("/register").AssertOK().AssertSee("建立你的帳號").AssertSee("驗證信")
	client.Get("/forgot-password").AssertOK().AssertSee("找回你的密碼")
	// Header carries always-visible member and cart icon buttons
	// (icon-only, outside the collapsible nav).
	client.Get("/menu").AssertOK().
		AssertSee("header-icons").
		AssertSee("header-icon-btn").
		AssertSee("data-member-link").
		AssertSee("data-cart-count").
		AssertSee("購物車")

	// Order lookup is the narrow card with the explanatory note.
	client.Get("/order/lookup").AssertOK().
		AssertSee("lookup-box").
		AssertSee("輸入訂單編號與訂購時留的電話")
}
