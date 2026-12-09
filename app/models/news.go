package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

type News struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Subtitle  *string   `json:"subtitle"`
	Summary   *string   `json:"summary"`
	Body      *string   `json:"body"`
	Image     *string   `json:"image"`
	Link      *string   `json:"link"`
	Sort      int       `json:"sort"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ListNews(ctx context.Context, onlyEnabled bool) ([]News, error) {
	q := db.Table("news").OrderBy("sort").OrderBy("id")
	if onlyEnabled {
		q = q.Where("enabled", "=", true)
	}
	return q.Get[News](ctx)
}

func FindNews(ctx context.Context, id int64) (News, error) {
	return db.Table("news").Find[News](ctx, id)
}

func SearchNews(ctx context.Context, keyword string, onlyEnabled bool) ([]News, error) {
	q := db.Table("news").OrderBy("sort").OrderBy("id")
	if onlyEnabled {
		q = q.Where("enabled", "=", true)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.WhereRaw("(title LIKE ? OR subtitle LIKE ?)", like, like)
	}
	return q.Get[News](ctx)
}
