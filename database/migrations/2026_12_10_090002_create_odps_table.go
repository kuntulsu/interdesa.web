package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOdpsTable(ctx context.Context) error {
	return schema.Create(ctx, "odps", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(100).Unique()
		table.String("name")
		table.ForeignID("sfp_id").Nullable().References("sfps").RestrictOnDelete()
		table.ForeignID("odc_id").Nullable().References("odcs").RestrictOnDelete()
		table.Decimal("latitude", 10, 7).Nullable()
		table.Decimal("longitude", 10, 7).Nullable()
		table.Integer("port_capacity").Unsigned().Nullable()
		table.String("splitter_ratio").Length(20).Nullable()
		table.Text("address").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
