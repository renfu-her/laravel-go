package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type Dish struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Image       *string   `json:"image"`
	PriceCents  int       `json:"price_cents"`
	Category    string    `json:"category"`
	Badge       *string   `json:"badge"`
	Available   bool      `json:"available"`
	Sort        int       `json:"sort"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (d Dish) Price() float64 { return float64(d.PriceCents) / 100 }

func ListDishes(ctx context.Context, onlyAvailable bool) ([]Dish, error) {
	q := db.Table("dishes").OrderBy("sort").OrderBy("id")
	if onlyAvailable {
		q = q.Where("available", "=", true)
	}
	return q.Get[Dish](ctx)
}

func FindDish(ctx context.Context, id int64) (Dish, error) {
	return db.Table("dishes").Find[Dish](ctx, id)
}
