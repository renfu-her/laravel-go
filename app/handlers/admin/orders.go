package admin

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var orderStatuses = []struct {
	Value string
	Label string
}{
	{"", "全部狀態"},
	{models.OrderNew, "新訂單"},
	{models.OrderPreparing, "備餐中"},
	{models.OrderReady, "待取餐"},
	{models.OrderDone, "完成"},
	{models.OrderCancelled, "已取消"},
}

type OrderRow struct {
	ID           int64
	Number       string
	StoreName    string
	CustomerName string
	Phone        string
	Total        int
	Status       string
	StatusLabel  string
	CreatedAt    string
}

type OrdersIndexData struct {
	Shell    ShellData
	Q        string
	Status   string
	Store    string
	Statuses []struct {
		Value string
		Label string
	}
	Stores  []models.Store
	Rows    []OrderRow
	Total   int
	HasRows bool
}

func ListOrders(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := r.URL.Query().Get("status")
	store := r.URL.Query().Get("store")

	query := db.Table("orders").OrderByDesc("id")
	if status != "" {
		query = query.Where("status", "=", status)
	}
	if store != "" {
		query = query.Where("store_name", "=", store)
	}
	if q != "" {
		like := "%" + q + "%"
		query = query.WhereRaw("(number LIKE ? OR customer_name LIKE ? OR phone LIKE ?)", like, like, like)
	}
	orders, err := query.Get[models.Order](r)
	if err != nil {
		return web.Fail(err)
	}
	stores, err := models.ListStores(r)
	if err != nil {
		return web.Fail(err)
	}
	data := OrdersIndexData{
		Shell: shell(r, "orders", "訂單管理"), Q: q, Status: status, Store: store,
		Statuses: orderStatuses, Stores: stores, Total: len(orders), HasRows: len(orders) > 0,
	}
	for _, o := range orders {
		data.Rows = append(data.Rows, OrderRow{
			ID: o.ID, Number: o.Number, StoreName: o.StoreName,
			CustomerName: o.CustomerName, Phone: o.Phone, Total: o.TotalCents / 100,
			Status: o.Status, StatusLabel: models.StatusLabel(o.Status),
			CreatedAt: o.CreatedAt.Format("01-02 15:04"),
		})
	}
	return web.View("admin.orders_index", data)
}

type StatusOption struct {
	Value string
	Label string
}

type AdminOrderItem struct {
	Name     string
	Unit     int
	Qty      int
	Subtotal int
}

type OrderDetailData struct {
	Shell     ShellData
	Order     models.Order
	Items     []AdminOrderItem
	Total     int
	Status    string
	Next      []StatusOption
	CanChange bool
}

func ShowOrder(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("order"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	order, err := models.FindOrder(r, id)
	if err != nil {
		return web.Fail(err)
	}
	items, err := models.OrderItems(r, id)
	if err != nil {
		return web.Fail(err)
	}
	views := make([]AdminOrderItem, 0, len(items))
	for _, it := range items {
		views = append(views, AdminOrderItem{
			Name: it.DishName, Unit: it.UnitPriceCents / 100,
			Qty: it.Qty, Subtotal: it.SubtotalCents / 100,
		})
	}
	next := []StatusOption{}
	for _, s := range []string{models.OrderNew, models.OrderPreparing, models.OrderReady, models.OrderDone, models.OrderCancelled} {
		if models.CanTransition(order.Status, s) {
			next = append(next, StatusOption{Value: s, Label: models.StatusLabel(s)})
		}
	}
	return web.View("admin.orders_show", OrderDetailData{
		Shell: shell(r, "orders", "訂單 "+order.Number),
		Order: order, Items: views, Total: order.TotalCents / 100,
		Status: models.StatusLabel(order.Status), Next: next, CanChange: len(next) > 0,
	})
}

func UpdateOrderStatus(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("order"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	var in struct {
		Status string `json:"status"`
	}
	_ = r.JSONInto(&in)
	if in.Status == "" {
		in.Status = r.FormValue("status")
	}
	order, err := models.FindOrder(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !models.CanTransition(order.Status, in.Status) {
		return web.JSON(map[string]any{"ok": false, "message": "此狀態不可轉換。"}).WithStatus(422)
	}
	if _, err := db.Table("orders").Where("id", "=", id).Update(r, db.Values{
		"status": in.Status, "updated_at": time.Now().UTC(),
	}); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "status": in.Status, "label": models.StatusLabel(in.Status)})
}
