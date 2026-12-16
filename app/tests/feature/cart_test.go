package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"app/tests"
)

func futurePickup() string {
	return time.Now().Add(2 * time.Hour).Format("2006-01-02T15:04")
}

func validOrder() map[string]any {
	return map[string]any{
		"store_name":    "林口仁愛店",
		"customer_name": "王小明",
		"phone":         "0912345678",
		"pickup_at":     futurePickup(),
		"note":          "少冰",
	}
}

func TestMenuRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/menu").AssertOK().
		AssertSee("紅蝦干貝海陸鍋").
		AssertSee("NT$ 199")
	dishes := client.GetJSON("/api/menu").AssertOK().JSON[[]any]()
	if len(dishes) != 7 {
		t.Fatalf("want 7 dishes, got %d", len(dishes))
	}
}

func TestCartFlow(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 1, "qty": 2}).
		AssertOK().AssertJSONPath("ok", true).AssertJSONPath("count", float64(2))

	cart := client.GetJSON("/api/cart").AssertOK().JSON[map[string]any]()
	if cart["total"] != float64(398) {
		t.Fatalf("want total 398, got %v", cart["total"])
	}

	client.PatchJSON("/api/cart/items/1", map[string]any{"qty": 1}).
		AssertOK().AssertJSONPath("total", float64(199))

	client.Get("/cart").AssertOK().AssertSee("紅蝦干貝海陸鍋")

	client.Delete("/api/cart/items/1").AssertOK().AssertJSONPath("count", float64(0))
	client.Get("/cart").AssertOK().AssertSee("購物車是空的")
}

func TestCartRejectsBadItems(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 9999, "qty": 1}).
		AssertNotFound()
	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 1, "qty": 0}).
		AssertOK()
	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 1, "qty": 99}).
		AssertOK().AssertJSONPath("count", float64(20))
}

func TestCheckoutValidation(t *testing.T) {
	client := tests.New(t)

	// Empty cart.
	bad := validOrder()
	client.PostJSON("/api/orders", bad).AssertUnprocessable().
		AssertJSONPath("message", "購物車是空的。")

	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 2, "qty": 1}).AssertOK()

	// Bad phone.
	badPhone := validOrder()
	badPhone["phone"] = "123"
	client.PostJSON("/api/orders", badPhone).AssertUnprocessable().
		AssertJSONPath("message", "電話格式不正確。")

	// Past pickup time.
	past := validOrder()
	past["pickup_at"] = time.Now().Add(-time.Hour).Format("2006-01-02T15:04")
	client.PostJSON("/api/orders", past).AssertUnprocessable().
		AssertJSONPath("message", "取餐時間需晚於現在 20 分鐘之後。")

	// Unknown store.
	noStore := validOrder()
	noStore["store_name"] = "火星店"
	client.PostJSON("/api/orders", noStore).AssertUnprocessable().
		AssertJSONPath("message", "分店不存在。")
}

func TestOrderFullChain(t *testing.T) {
	t.Setenv("CAPTCHA_TEST_CODE", "test123")
	client := tests.New(t)

	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 3, "qty": 2}).AssertOK()

	res := client.PostJSON("/api/orders", validOrder())
	res.AssertCreated().AssertJSONPath("ok", true)
	created := res.JSON[map[string]any]()
	number, _ := created["number"].(string)
	if number == "" {
		t.Fatal("want order number in response")
	}
	id := int64(created["id"].(float64))

	client.Get("/order/success").AssertOK().AssertSee(number)
	client.GetJSON("/api/cart/count").AssertOK().AssertJSONPath("count", float64(0))

	client.GetJSON("/api/orders/lookup?no="+url.QueryEscape(number)+"&phone=0912345678").
		AssertOK().AssertJSONPath("ok", true).
		AssertJSONPath("status_label", "新訂單")

	client.GetJSON("/api/orders/lookup?no=" + url.QueryEscape(number) + "&phone=0900000000").
		AssertNotFound()

	// Same session logs in as admin and manages the order.
	client.Get("/backend/login").AssertOK()
	client.Post("/backend/login", url.Values{
		"email":    {"admin@admin.com"},
		"password": {"Admin@123"},
		"captcha":  {"test123"},
	}).AssertOK()
	client.Get("/backend/orders").AssertOK().AssertSee(number)
	client.Get(fmt.Sprintf("/backend/orders/%d", id)).AssertOK().AssertSee(number)

	// Illegal jump new -> done is rejected.
	client.PatchJSON(fmt.Sprintf("/backend/orders/%d/status", id), map[string]any{"status": "done"}).
		AssertUnprocessable()
	// Legal flow: new -> preparing -> ready -> done.
	client.PatchJSON(fmt.Sprintf("/backend/orders/%d/status", id), map[string]any{"status": "preparing"}).
		AssertOK().AssertJSONPath("label", "備餐中")
	client.PatchJSON(fmt.Sprintf("/backend/orders/%d/status", id), map[string]any{"status": "ready"}).
		AssertOK()
	client.PatchJSON(fmt.Sprintf("/backend/orders/%d/status", id), map[string]any{"status": "done"}).
		AssertOK()
	// Terminal state is locked.
	client.PatchJSON(fmt.Sprintf("/backend/orders/%d/status", id), map[string]any{"status": "cancelled"}).
		AssertUnprocessable()
}

func TestAdminOrdersRequireLogin(t *testing.T) {
	client := tests.New(t)
	guest := client.NewBrowser()
	guest.Get("/backend/orders").AssertOK().AssertSee("後台登入")
}

func TestCheckoutThrottle(t *testing.T) {
	client := tests.New(t)
	for i := 0; i < 30; i++ {
		client.PostJSON("/api/cart/items", map[string]any{"dish_id": 1, "qty": 1}).AssertOK()
		client.PostJSON("/api/orders", validOrder()).AssertCreated()
	}
	client.PostJSON("/api/cart/items", map[string]any{"dish_id": 1, "qty": 1}).AssertOK()
	client.PostJSON("/api/orders", validOrder()).AssertTooManyRequests()
}
