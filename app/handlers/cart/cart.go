package cart

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/web"

	"app/models"
)

const cartSessionKey = "cart.json"
const maxQtyPerItem = 20

// loadCart reads the session cart as dishID -> qty. Corrupt data resets to empty.
func loadCart(r *web.Request) map[int64]int {
	cart := map[int64]int{}
	raw, _ := r.Session().Get(cartSessionKey).(string)
	if raw == "" {
		return cart
	}
	var decoded map[string]int
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return cart
	}
	for k, v := range decoded {
		id, err := strconv.ParseInt(k, 10, 64)
		if err != nil || v <= 0 {
			continue
		}
		cart[id] = v
	}
	return cart
}

func saveCart(r *web.Request, cart map[int64]int) {
	encoded := map[string]int{}
	for id, qty := range cart {
		if qty > 0 {
			encoded[strconv.FormatInt(id, 10)] = qty
		}
	}
	raw, _ := json.Marshal(encoded)
	r.Session().Put(cartSessionKey, string(raw))
}

type CartItemView struct {
	DishID        int64  `json:"dish_id"`
	Name          string `json:"name"`
	UnitPrice     int    `json:"unit"`
	Qty           int    `json:"qty"`
	Subtotal      int    `json:"subtotal"`
	UnitCents     int    `json:"-"`
	SubtotalCents int    `json:"-"`
}

type CartView struct {
	Items      []CartItemView `json:"items"`
	Total      int            `json:"total"`
	TotalCents int            `json:"-"`
	Count      int            `json:"count"`
}

func buildCart(r *web.Request) (CartView, error) {
	cart := loadCart(r)
	view := CartView{}
	for id, qty := range cart {
		dish, err := models.FindDish(r, id)
		if err != nil {
			continue
		}
		if !dish.Available {
			continue
		}
		if qty > maxQtyPerItem {
			qty = maxQtyPerItem
		}
		line := CartItemView{
			DishID: id, Name: dish.Name, UnitPrice: dish.PriceCents / 100,
			Qty: qty, Subtotal: dish.PriceCents * qty / 100,
			UnitCents: dish.PriceCents, SubtotalCents: dish.PriceCents * qty,
		}
		view.Items = append(view.Items, line)
		view.Total += line.Subtotal
		view.TotalCents += dish.PriceCents * qty
		view.Count += qty
	}
	return view, nil
}

func cartCount(r *web.Request) int {
	n := 0
	for _, qty := range loadCart(r) {
		n += qty
	}
	return n
}

// GET /api/menu — public dish list.
func MenuAPI(r *web.Request) *web.Response {
	dishes, err := models.ListDishes(r, true)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(dishes)
}

// GET /api/cart/count
func CountAPI(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"count": cartCount(r)})
}

// GET /api/cart
func ShowAPI(r *web.Request) *web.Response {
	view, err := buildCart(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(view)
}

type itemInput struct {
	DishID int64 `json:"dish_id"`
	Qty    int   `json:"qty"`
}

// POST /api/cart/items {dish_id, qty}
func AddAPI(r *web.Request) *web.Response {
	var in itemInput
	if err := r.JSONInto(&in); err != nil || in.DishID == 0 {
		// Fall back to form posts.
		id, _ := strconv.ParseInt(r.FormValue("dish_id"), 10, 64)
		qty, _ := strconv.Atoi(r.FormValue("qty"))
		in = itemInput{DishID: id, Qty: qty}
	}
	if in.DishID == 0 {
		return web.JSON(map[string]any{"ok": false, "message": "請選擇品項。"}).WithStatus(422)
	}
	if in.Qty <= 0 {
		in.Qty = 1
	}
	if in.Qty > maxQtyPerItem {
		in.Qty = maxQtyPerItem
	}
	dish, err := models.FindDish(r, in.DishID)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "message": "找不到該品項。"}).WithStatus(404)
	}
	if !dish.Available {
		return web.JSON(map[string]any{"ok": false, "message": "該品項已下架。"}).WithStatus(422)
	}
	cart := loadCart(r)
	cart[in.DishID] += in.Qty
	if cart[in.DishID] > maxQtyPerItem {
		cart[in.DishID] = maxQtyPerItem
	}
	saveCart(r, cart)
	return web.JSON(map[string]any{"ok": true, "count": cartCount(r)})
}

// PATCH /api/cart/items/{dish} {qty} — qty 0 removes the line.
func UpdateAPI(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("dish"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	var in struct {
		Qty int `json:"qty"`
	}
	_ = r.JSONInto(&in)
	if r.FormValue("qty") != "" {
		in.Qty, _ = strconv.Atoi(r.FormValue("qty"))
	}
	cart := loadCart(r)
	if _, ok := cart[id]; !ok {
		return web.JSON(map[string]any{"ok": false, "message": "購物車沒有該品項。"}).WithStatus(404)
	}
	if in.Qty <= 0 {
		delete(cart, id)
	} else {
		if in.Qty > maxQtyPerItem {
			in.Qty = maxQtyPerItem
		}
		dish, err := models.FindDish(r, id)
		if err != nil || !dish.Available {
			delete(cart, id)
			return web.JSON(map[string]any{"ok": false, "message": "該品項已下架，已移除。"}).WithStatus(422)
		}
		cart[id] = in.Qty
	}
	saveCart(r, cart)
	view, err := buildCart(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"ok": true, "count": view.Count, "total": view.Total})
}

// DELETE /api/cart/items/{dish}
func RemoveAPI(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("dish"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}
	cart := loadCart(r)
	delete(cart, id)
	saveCart(r, cart)
	return web.JSON(map[string]any{"ok": true, "count": cartCount(r)})
}

// DELETE /api/cart
func ClearAPI(r *web.Request) *web.Response {
	r.Session().Forget(cartSessionKey)
	return web.JSON(map[string]any{"ok": true, "count": 0})
}

// ShowMenu renders the public menu page.
func ShowMenu(r *web.Request) *web.Response {
	dishes, err := models.ListDishes(r, true)
	if err != nil {
		return web.Fail(err)
	}
	type row struct {
		ID     int64
		Name   string
		Desc   string
		Price  string
		Badge  string
		Image  string
		Alt    string
		Source string
	}
	rows := make([]row, 0, len(dishes))
	for i, d := range dishes {
		desc := ""
		if d.Description != nil {
			desc = *d.Description
		}
		badge := ""
		if d.Badge != nil {
			badge = *d.Badge
		}
		rows = append(rows, row{
			ID: d.ID, Name: d.Name, Desc: desc,
			Price: "NT$ " + itoa(d.PriceCents/100), Badge: badge,
			Image:  models.DishImageURL(d.Image, i),
			Alt:    d.Name + "，鍋物與配料",
			Source: models.DishImageSource(d.Image),
		})
	}
	return web.View("menu", map[string]any{"Dishes": rows})
}

// ShowCart renders the cart page from the session cart.
func ShowCart(r *web.Request) *web.Response {
	view, err := buildCart(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("cart", map[string]any{
		"Items": view.Items, "Total": view.Total, "Count": view.Count,
	})
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
