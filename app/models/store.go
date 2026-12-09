package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type Store struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Photo     *string   `json:"photo"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	MapsURL   *string   `json:"maps_url"`
	FbURL     *string   `json:"fb_url"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ListStores(ctx context.Context) ([]Store, error) {
	return db.Table("stores").OrderBy("sort").OrderBy("id").Get[Store](ctx)
}

type Testimonial struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Stars     int       `json:"stars"`
	Body      string    `json:"body"`
	Avatar    *string   `json:"avatar"`
	Sort      int       `json:"sort"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ListTestimonials(ctx context.Context) ([]Testimonial, error) {
	return db.Table("testimonials").OrderBy("sort").OrderBy("id").Get[Testimonial](ctx)
}
