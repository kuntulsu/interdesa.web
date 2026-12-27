package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSuspendedAtToCustomers(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
	})
}
