package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContentTables(ctx context.Context) error {
	if err := schema.Create(ctx, "dishes", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.String("image").Nullable()
		table.Integer("price_cents").Default(0)
		table.String("category").Default("hotpot")
		table.String("badge").Nullable()
		table.Boolean("available").Default(true)
		table.Integer("sort").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "news", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("subtitle").Nullable()
		table.Text("summary").Nullable()
		table.Text("body").Nullable()
		table.String("image").Nullable()
		table.String("link").Nullable()
		table.Integer("sort").Default(0)
		table.Boolean("enabled").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "stores", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("photo").Nullable()
		table.String("address")
		table.String("phone")
		table.String("maps_url").Nullable()
		table.String("fb_url").Nullable()
		table.Integer("sort").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "testimonials", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("stars").Default(5)
		table.Text("body")
		table.String("avatar").Nullable()
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
}
