package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

func loginAsAdmin(t *testing.T) *laraveltest.Client {
	t.Helper()
	t.Setenv("CAPTCHA_TEST_CODE", "test123")
	client := tests.New(t)
	client.Get("/admin/login").AssertOK()
	client.Post("/admin/login", url.Values{
		"email":    {"admin@admin.com"},
		"password": {"admin123"},
		"captcha":  {"test123"},
	}).AssertOK().AssertSee("最新消息")
	return client
}

func TestAdminLoginPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/admin/login").
		AssertOK().
		AssertSee("後台登入").
		AssertSee("/admin/captcha").
		AssertSee("請輸入上方驗證碼")
}

func TestAdminGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)
	client.Get("/admin/news").AssertOK().AssertSee("後台登入")
	client.Get("/admin/uploads").AssertOK().AssertSee("後台登入")
}

func TestAdminLoginRejectsWrongCaptcha(t *testing.T) {
	t.Setenv("CAPTCHA_TEST_CODE", "test123")
	client := tests.New(t)
	client.Get("/admin/login").AssertOK()
	client.Post("/admin/login", url.Values{
		"email":    {"admin@admin.com"},
		"password": {"admin123"},
		"captcha":  {"wrong"},
	}).AssertOK().AssertSee("驗證碼錯誤")
}

func TestAdminLoginRejectsWrongPassword(t *testing.T) {
	t.Setenv("CAPTCHA_TEST_CODE", "test123")
	client := tests.New(t)
	client.Get("/admin/login").AssertOK()
	client.Post("/admin/login", url.Values{
		"email":    {"admin@admin.com"},
		"password": {"nope"},
		"captcha":  {"test123"},
	}).AssertOK().AssertSee("登入失敗")
}

func TestAdminNewsCRUD(t *testing.T) {
	client := loginAsAdmin(t)

	// Create.
	client.Post("/admin/news", url.Values{
		"title":   {"測試消息"},
		"summary": {"摘要"},
		"image":   {"/storage/uploads/test.png"},
		"enabled": {"on"},
	}).AssertOK()
	client.Get("/admin/news").AssertOK().AssertSee("測試消息")

	// Validation: title required.
	client.Post("/admin/news", url.Values{
		"image": {"/storage/uploads/test.png"},
	}).AssertOK().AssertSee("請填寫標題")

	// Validation: image required.
	client.Post("/admin/news", url.Values{
		"title": {"沒圖的消息"},
	}).AssertOK().AssertSee("請上傳消息圖片")

	// Toggle seeded row off and back on.
	client.PatchJSON("/admin/news/1/enabled", map[string]any{"enabled": false}).
		AssertOK().AssertJSONPath("ok", true)
	client.Get("/").AssertOK().AssertDontSee("12月限定")
	client.PatchJSON("/admin/news/1/enabled", map[string]any{"enabled": true}).
		AssertOK().AssertJSONPath("enabled", true)
	client.Get("/").AssertOK().AssertSee("12月限定")

	// Move down then up.
	client.Post("/admin/news/1/move", url.Values{"dir": {"down"}}).AssertOK()
	client.Post("/admin/news/1/move", url.Values{"dir": {"up"}}).AssertOK()

	// Edit page renders with values.
	client.Get("/admin/news/1/edit").AssertOK().AssertSee("12月限定")

	// Update keeps us on the edit page.
	client.Post("/admin/news/1", url.Values{
		"title":   {"12月限定（已更新）"},
		"image":   {"/storage/uploads/test.png"},
		"enabled": {"on"},
	}).AssertOK().AssertSee("已儲存")
	client.Get("/admin/news").AssertOK().AssertSee("12月限定（已更新）")

	// Delete.
	client.Delete("/admin/news/1").AssertOK().AssertJSONPath("ok", true)
	client.Get("/admin/news").AssertOK().AssertDontSee("12月限定（已更新）")
}

func TestAdminUploadAcceptsImages(t *testing.T) {
	client := loginAsAdmin(t)
	client.Upload("/admin/uploads", nil, webtest.FakeImage("file", "promo.png", 40, 20)).
		AssertOK().AssertJSONPath("ok", true)
	client.Get("/admin/uploads").AssertOK().AssertSee("uploads/")
}

func TestAdminUploadRejectsNonImages(t *testing.T) {
	client := loginAsAdmin(t)
	client.Upload("/admin/uploads", nil, webtest.File{
		Field: "file", Name: "evil.exe", Content: []byte("MZ fake executable"),
	}).AssertUnprocessable().
		AssertJSONPath("message", "只支援 PNG、JPG、GIF。")
}
