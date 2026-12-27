package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSubscriptionIDToCustomers(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.ForeignID("subscription_id").Nullable().Constrained().RestrictOnDelete()
	})
}
