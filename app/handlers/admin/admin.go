package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

type Module struct {
	Name string
	Path string
	Key  string
}

var Modules = []Module{
	{Key: "uploads", Name: "圖片上傳", Path: "/admin/uploads"},
	{Key: "news", Name: "最新消息", Path: "/admin/news"},
	{Key: "dishes", Name: "人氣鍋物推薦", Path: "/admin/dishes"},
	{Key: "menus", Name: "菜單介紹", Path: "/admin/menus"},
	{Key: "stores", Name: "全台分店", Path: "/admin/stores"},
	{Key: "partners", Name: "夥伴招募", Path: "/admin/partners"},
	{Key: "applications", Name: "夥伴招募表單", Path: "/admin/applications"},
	{Key: "contacts", Name: "聯絡我們", Path: "/admin/contacts"},
	{Key: "testimonials", Name: "顧客好評", Path: "/admin/testimonials"},
	{Key: "users", Name: "帳號管理", Path: "/admin/users"},
	{Key: "seo", Name: "SEO 設定", Path: "/admin/seo"},
	{Key: "orders", Name: "訂單管理", Path: "/admin/orders"},
}

func currentAdmin(r *web.Request) *models.User {
	if !auth.Check(r) {
		return nil
	}
	u := models.CurrentUser(r)
	if u == nil || !u.IsAdmin {
		return nil
	}
	return u
}

// RequireAdmin allows only signed-in admins. JSON requests fail with
// 401/403; browsers are redirected to the admin login page.
func RequireAdmin(r *web.Request, next web.Next) *web.Response {
	u := currentAdmin(r)
	if u == nil {
		if r.ExpectsJSON() || r.WantsJSON() || r.IsAJAX() {
			if !auth.Check(r) {
				return web.JSON(map[string]any{"message": "Unauthenticated."}).WithStatus(401)
			}
			return web.JSON(map[string]any{"message": "Forbidden."}).WithStatus(403)
		}
		if !auth.Check(r) {
			return web.Redirect("/admin/login")
		}
		return web.Redirect("/admin/login")
	}
	return next(r)
}

type ShellData struct {
	Admin   *models.User
	Modules []Module
	Active  string
	Title   string
}

func shell(r *web.Request, active, title string) ShellData {
	return ShellData{Admin: currentAdmin(r), Modules: Modules, Active: active, Title: title}
}

func Placeholder(key, title string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return web.View("admin.placeholder", map[string]any{
			"Shell": shell(r, key, title),
			"Title": title,
		})
	}
}
