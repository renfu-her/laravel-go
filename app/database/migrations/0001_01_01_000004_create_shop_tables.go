package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShopTables(ctx context.Context) error {
	if err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.String("store_name")
		table.String("customer_name")
		table.String("phone")
		table.DateTime("pickup_at").Nullable()
		table.Text("note").Nullable()
		table.Integer("total_cents").Default(0)
		table.String("status").Default("new")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id")
		table.String("dish_name")
		table.Integer("unit_price_cents").Default(0)
		table.Integer("qty").Default(1)
		table.Integer("subtotal_cents").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	})
}
