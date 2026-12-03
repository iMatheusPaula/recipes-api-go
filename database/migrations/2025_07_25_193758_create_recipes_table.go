package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRecipesTable(ctx context.Context) error {
	return schema.Create(ctx, "recipes", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Nullable()
		table.Text("ingredients")
		table.Text("instructions")
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()
	})
}
