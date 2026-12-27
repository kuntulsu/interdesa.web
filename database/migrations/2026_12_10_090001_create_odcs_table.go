package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOdcsTable(ctx context.Context) error {
	return schema.Create(ctx, "odcs", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(100).Unique()
		table.String("name")
		table.ForeignID("parent_sfp_id").Nullable().References("sfps").RestrictOnDelete()
		table.ForeignID("parent_odc_id").Nullable().References("odcs").RestrictOnDelete()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Integer("port_capacity").Unsigned().Nullable()
		table.Text("address").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
