package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.String("name").Nullable()
		table.TinyInteger("rating").Unsigned()
		table.Text("comment").Nullable()
		table.String("ip_address")
		table.Timestamps()
	})
}
