package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSfpsTable(ctx context.Context) error {
	return schema.Create(ctx, "sfps", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(100).Unique()
		table.String("name")
		table.String("device_name").Nullable()
		table.String("port_name").Nullable()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
