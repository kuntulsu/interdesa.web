package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNetworkLocationToCustomers(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.ForeignID("odp_id").Nullable().References("odps").NullOnDelete()
		table.String("odp_port").Length(20).Nullable()
	})
}
