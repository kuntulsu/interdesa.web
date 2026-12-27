package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Decimal("price", 12, 2)
		table.String("mikrotik_profile")
		table.Timestamps()
	})
}
