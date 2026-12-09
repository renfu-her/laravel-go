package models

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"go.laravel.com/db"
)

const (
	OrderNew       = "new"
	OrderPreparing = "preparing"
	OrderReady     = "ready"
	OrderDone      = "done"
	OrderCancelled = "cancelled"
)

var orderTransitions = map[string][]string{
	OrderNew:       {OrderPreparing, OrderCancelled},
	OrderPreparing: {OrderReady, OrderCancelled},
	OrderReady:     {OrderDone, OrderCancelled},
}

func CanTransition(from, to string) bool {
	for _, next := range orderTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

var statusLabels = map[string]string{
	OrderNew:       "新訂單",
	OrderPreparing: "備餐中",
	OrderReady:     "待取餐",
	OrderDone:      "完成",
	OrderCancelled: "已取消",
}

func StatusLabel(status string) string {
	if s, ok := statusLabels[status]; ok {
		return s
	}
	return status
}

type Order struct {
	ID           int64      `json:"id"`
	Number       string     `json:"number"`
	StoreName    string     `json:"store_name"`
	CustomerName string     `json:"customer_name"`
	Phone        string     `json:"phone"`
	PickupAt     *time.Time `json:"pickup_at"`
	Note         *string    `json:"note"`
	TotalCents   int        `json:"total_cents"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type OrderItem struct {
	ID             int64     `json:"id"`
	OrderID        int64     `json:"order_id"`
	DishName       string    `json:"dish_name"`
	UnitPriceCents int       `json:"unit_price_cents"`
	Qty            int       `json:"qty"`
	SubtotalCents  int       `json:"subtotal_cents"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CartLine struct {
	DishID         int64
	DishName       string
	UnitPriceCents int
	Qty            int
}

func (l CartLine) Subtotal() int { return l.UnitPriceCents * l.Qty }

func GenerateOrderNumber(now time.Time) string {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("HB%s%04d", now.Format("20060102150405"), now.Nanosecond()%10000)
	}
	return fmt.Sprintf("HB%s%04d", now.Format("20060102150405"), int(b[0])<<8|int(b[1])%10000)
}

func ListOrders(ctx context.Context, status, storeName string) ([]Order, error) {
	q := db.Table("orders").OrderByDesc("id")
	if status != "" {
		q = q.Where("status", "=", status)
	}
	if storeName != "" {
		q = q.Where("store_name", "=", storeName)
	}
	return q.Get[Order](ctx)
}

func FindOrder(ctx context.Context, id int64) (Order, error) {
	return db.Table("orders").Find[Order](ctx, id)
}

func FindOrderByNumber(ctx context.Context, number, phone string) (Order, error) {
	return db.Table("orders").
		Where("number", "=", number).
		Where("phone", "=", phone).
		First[Order](ctx)
}

func OrderItems(ctx context.Context, orderID int64) ([]OrderItem, error) {
	return db.Table("order_items").Where("order_id", "=", orderID).OrderBy("id").Get[OrderItem](ctx)
}
