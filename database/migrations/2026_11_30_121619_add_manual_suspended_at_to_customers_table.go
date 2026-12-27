package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addManualSuspendedAtToCustomers(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.Timestamp("manual_suspended_at").Nullable()
	})
}
