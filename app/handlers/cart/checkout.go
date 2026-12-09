package cart

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var phoneDigits = regexp.MustCompile(`^0\d{8,9}$`)
var taipei = time.FixedZone("CST", 8*3600)

func cleanPhone(input string) string {
	var b strings.Builder
	for _, r := range input {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type orderInput struct {
	StoreName    string
	CustomerName string
	Phone        string
	PickupAt     string
	Note         string
}

func readOrderInput(r *web.Request) orderInput {
	var in struct {
		StoreName    string `json:"store_name"`
		CustomerName string `json:"customer_name"`
		Phone        string `json:"phone"`
		PickupAt     string `json:"pickup_at"`
		Note         string `json:"note"`
	}
	_ = r.JSONInto(&in)
	if r.FormValue("store_name") != "" || r.FormValue("customer_name") != "" {
		in.StoreName = r.FormValue("store_name")
		in.CustomerName = r.FormValue("customer_name")
		in.Phone = r.FormValue("phone")
		in.PickupAt = r.FormValue("pickup_at")
		in.Note = r.FormValue("note")
	}
	return orderInput{
		StoreName:    strings.TrimSpace(in.StoreName),
		CustomerName: strings.TrimSpace(in.CustomerName),
		Phone:        cleanPhone(in.Phone),
		PickupAt:     strings.TrimSpace(in.PickupAt),
		Note:         strings.TrimSpace(in.Note),
	}
}

func validateOrder(r *web.Request, in orderInput, total int) (time.Time, string) {
	if in.StoreName == "" {
		return time.Time{}, "請選擇取餐分店。"
	}
	stores, err := models.ListStores(r)
	if err != nil {
		return time.Time{}, "系統忙線中請稍後再試。"
	}
	found := false
	for _, s := range stores {
		if s.Name == in.StoreName {
			found = true
			break
		}
	}
	if !found {
		return time.Time{}, "分店不存在。"
	}
	if in.CustomerName == "" {
		return time.Time{}, "請填寫姓名。"
	}
	if !phoneDigits.MatchString(in.Phone) {
		return time.Time{}, "電話格式不正確。"
	}
	if in.PickupAt == "" {
		return time.Time{}, "請選擇取餐時間。"
	}
	pickup, err := time.ParseInLocation("2006-01-02T15:04", in.PickupAt, taipei)
	if err != nil {
		return time.Time{}, "取餐時間格式不正確。"
	}
	if pickup.Before(time.Now().Add(20 * time.Minute)) {
		return time.Time{}, "取餐時間需晚於現在 20 分鐘之後。"
	}
	if total <= 0 {
		return time.Time{}, "購物車是空的。"
	}
	return pickup, ""
}

// PlaceOrder creates an order atomically from the session cart.
// Accepts JSON (returns JSON) or a form post (redirects to the success page).
func PlaceOrder(r *web.Request) *web.Response {
	in := readOrderInput(r)
	view, err := buildCart(r)
	if err != nil {
		return web.Fail(err)
	}
	total := view.TotalCents
	pickup, msg := validateOrder(r, in, total)
	isJSON := r.ExpectsJSON() || r.WantsJSON() || r.IsAJAX() ||
		strings.Contains(r.Header.Get("Content-Type"), "application/json")
	fail := func(message string) *web.Response {
		if isJSON {
			return web.JSON(map[string]any{"ok": false, "message": message}).WithStatus(422)
		}
		return web.View("checkout", checkoutData(r, view, message, in))
	}
	if msg != "" {
		return fail(msg)
	}
	if len(view.Items) == 0 {
		return fail("購物車是空的。")
	}
	now := time.Now().UTC()
	var number string
	var orderID int64
	for attempt := 0; attempt < 3; attempt++ {
		number = models.GenerateOrderNumber(now)
		err = db.Transaction(r, func(ctx context.Context) error {
			id, txErr := db.Table("orders").InsertGetID(ctx, db.Values{
				"number": number, "store_name": in.StoreName,
				"customer_name": in.CustomerName, "phone": in.Phone,
				"pickup_at": pickup.UTC(), "note": nullStr(in.Note),
				"total_cents": total, "status": models.OrderNew,
				"created_at": now, "updated_at": now,
			})
			if txErr != nil {
				return txErr
			}
			orderID = id
			for _, line := range view.Items {
				if txErr := insertOrderItem(ctx, id, line, now); txErr != nil {
					return txErr
				}
			}
			return nil
		})
		if err == nil {
			break
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			break
		}
	}
	if err != nil {
		return fail("建單失敗請稍後再試。")
	}
	saveCart(r, map[int64]int{})
	r.Session().Put("last_order", number)
	if isJSON {
		return web.JSON(map[string]any{"ok": true, "number": number, "id": orderID}).WithStatus(201)
	}
	return web.Redirect("/order/success")
}

func insertOrderItem(ctx context.Context, orderID int64, line CartItemView, now time.Time) error {
	return db.Table("order_items").Insert(ctx, db.Values{
		"order_id": orderID, "dish_name": line.Name,
		"unit_price_cents": line.UnitCents, "qty": line.Qty,
		"subtotal_cents": line.SubtotalCents,
		"created_at":     now, "updated_at": now,
	})
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type CheckoutPageData struct {
	Stores []models.Store
	Items  []CartItemView
	Total  int
	Count  int
	Error  string
	Input  orderInput
}

func checkoutData(r *web.Request, view CartView, errmsg string, in orderInput) CheckoutPageData {
	stores, _ := models.ListStores(r)
	return CheckoutPageData{
		Stores: stores, Items: view.Items, Total: view.Total,
		Count: view.Count, Error: errmsg, Input: in,
	}
}

// ShowCheckout renders the checkout form.
func ShowCheckout(r *web.Request) *web.Response {
	view, err := buildCart(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(view.Items) == 0 {
		return web.Redirect("/cart")
	}
	return web.View("checkout", checkoutData(r, view, "", orderInput{}))
}

type successItem struct {
	Name     string
	Unit     int
	Qty      int
	Subtotal int
}

func successData(order models.Order, items []models.OrderItem) map[string]any {
	lines := make([]successItem, 0, len(items))
	for _, it := range items {
		lines = append(lines, successItem{
			Name: it.DishName, Unit: it.UnitPriceCents / 100,
			Qty: it.Qty, Subtotal: it.SubtotalCents / 100,
		})
	}
	return map[string]any{
		"Number": order.Number, "StoreName": order.StoreName,
		"CustomerName": order.CustomerName, "Phone": order.Phone,
		"Items": lines, "Total": order.TotalCents / 100,
		"StatusLabel": models.StatusLabel(order.Status),
	}
}

// ShowSuccess renders the order success page for the session's last order.
func ShowSuccess(r *web.Request) *web.Response {
	number, _ := r.Session().Get("last_order").(string)
	if number == "" {
		return web.Redirect("/cart")
	}
	order, err := db.Table("orders").Where("number", "=", number).First[models.Order](r)
	if err != nil {
		return web.Redirect("/cart")
	}
	items, err := models.OrderItems(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("order_success", successData(order, items))
}

// ShowLookup renders the order lookup page.
func ShowLookup(r *web.Request) *web.Response {
	return web.View("order_lookup", nil)
}

// LookupAPI finds an order by number + phone for guests.
func LookupAPI(r *web.Request) *web.Response {
	number := r.URL.Query().Get("no")
	if number == "" {
		number = r.FormValue("no")
	}
	phone := cleanPhone(r.URL.Query().Get("phone"))
	if phone == "" {
		phone = cleanPhone(r.FormValue("phone"))
	}
	if number == "" || phone == "" {
		return web.JSON(map[string]any{"ok": false, "message": "請輸入訂單編號與電話。"}).WithStatus(422)
	}
	order, err := models.FindOrderByNumber(r, number, phone)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "message": "查無此訂單。"}).WithStatus(404)
	}
	items, err := models.OrderItems(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}
	type lookupItem struct {
		Name     string `json:"dish_name"`
		Unit     int    `json:"unit"`
		Qty      int    `json:"qty"`
		Subtotal int    `json:"subtotal"`
	}
	lines := make([]lookupItem, 0, len(items))
	for _, it := range items {
		lines = append(lines, lookupItem{
			Name: it.DishName, Unit: it.UnitPriceCents / 100,
			Qty: it.Qty, Subtotal: it.SubtotalCents / 100,
		})
	}
	return web.JSON(map[string]any{
		"ok": true,
		"order": map[string]any{
			"number": order.Number, "store_name": order.StoreName,
			"customer_name": order.CustomerName, "total": order.TotalCents / 100,
		},
		"items":        lines,
		"status_label": models.StatusLabel(order.Status),
	})
}
