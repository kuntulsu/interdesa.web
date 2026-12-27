package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("nik").Length(16).Unique()
		table.String("name")
		table.Text("address")
		table.String("phone").Length(25)
		table.Integer("radius_id").Unsigned().Nullable().Unique()
		table.Timestamps()
	})
}
