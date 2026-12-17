package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminH "app/handlers/admin"
	"app/handlers/cart"
	"app/handlers/home"
	"app/handlers/member"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)

	route.Get("/menu", cart.ShowMenu)
	route.Get("/cart", cart.ShowCart)
	route.Get("/checkout", cart.ShowCheckout)
	route.Get("/order/success", cart.ShowSuccess)
	route.Get("/order/lookup", cart.ShowLookup)

	// Storefront member account (shares the users table/session with
	// the backend; is_admin decides backend access).
	route.Get("/login", member.ShowLogin)
	route.Post("/login", member.StoreLogin)
	route.Post("/logout", member.DestroySession)
	route.Get("/register", member.ShowRegister)
	route.Post("/register", member.StoreRegister)
	route.Get("/account", member.ShowAccount)
	route.Get("/email/verify", member.ShowVerifyNotice)
	route.Post("/email/verify", member.ResendVerification)
	route.Get("/email/verify/{id}/{hash}", member.VerifyEmailClick).Name("verification.verify")
	route.Get("/forgot-password", member.ShowForgot)
	route.Post("/forgot-password", member.StoreForgot)
	route.Get("/password/reset/{token}", member.ShowReset).Name("password.reset")
	route.Post("/password/reset/{token}", member.StoreReset)
	route.Get("/api/auth/me", member.MeAPI)

	// Session-backed storefront APIs (session lives in the web group).
	route.Get("/api/menu", cart.MenuAPI)
	route.Get("/api/cart", cart.ShowAPI)
	route.Get("/api/cart/count", cart.CountAPI)
	route.Post("/api/cart/items", cart.AddAPI)
	route.Patch("/api/cart/items/{dish}", cart.UpdateAPI)
	route.Delete("/api/cart/items/{dish}", cart.RemoveAPI)
	route.Delete("/api/cart", cart.ClearAPI)
	route.Post("/api/orders", cart.PlaceOrder).Middleware(middleware.ThrottlePerMinute(30))
	route.Get("/api/orders/lookup", cart.LookupAPI)

	// Placeholder until its feature lands (follow-up).
	route.Get("/news", placeholder("消息列表建置中，敬請期待。"))

	admin := route.Prefix("/backend")
	admin.Get("/login", adminH.ShowLogin).Name("login")
	admin.Post("/login", adminH.StoreLogin)
	admin.Post("/logout", adminH.DestroySession)
	admin.Get("/captcha", adminH.ServeCaptcha)
	admin.Post("/captcha/refresh", adminH.RefreshCaptcha)

	admin.Middleware(auth.Authenticate{}, web.MiddlewareFunc(adminH.RequireAdmin)).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.Redirect("/backend/news")
		})

		route.Get("/news", adminH.ListNews)
		route.Get("/news/create", adminH.ShowNewsCreate)
		route.Post("/news", adminH.StoreNews)
		route.Get("/news/{news}/edit", adminH.ShowNewsEdit)
		route.Post("/news/{news}", adminH.UpdateNews)
		route.Patch("/news/{news}/enabled", adminH.ToggleNews)
		route.Post("/news/{news}/move", adminH.MoveNews)
		route.Delete("/news/{news}", adminH.DestroyNews)

		route.Get("/uploads", adminH.ListUploads)
		route.Post("/uploads", adminH.StoreUpload)

		route.Get("/dishes", adminH.Placeholder("dishes", "人氣鍋物推薦"))
		route.Get("/menus", adminH.Placeholder("menus", "菜單介紹"))
		route.Get("/stores", adminH.Placeholder("stores", "全台分店"))
		route.Get("/partners", adminH.Placeholder("partners", "夥伴招募"))
		route.Get("/applications", adminH.Placeholder("applications", "夥伴招募表單"))
		route.Get("/contacts", adminH.Placeholder("contacts", "聯絡我們"))
		route.Get("/testimonials", adminH.Placeholder("testimonials", "顧客好評"))
		route.Get("/users", adminH.Placeholder("users", "帳號管理"))
		route.Get("/seo", adminH.Placeholder("seo", "SEO 設定"))

		route.Get("/orders", adminH.ListOrders)
		route.Get("/orders/{order}", adminH.ShowOrder)
		route.Patch("/orders/{order}/status", adminH.UpdateOrderStatus)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func placeholder(message string) func(*web.Request) *web.Response {
	return func(*web.Request) *web.Response {
		return web.Text(message)
	}
}
