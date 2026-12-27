package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNetworkLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "network_links", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.ForeignID("from_sfp_id").Nullable().References("sfps").RestrictOnDelete()
		table.ForeignID("from_odc_id").Nullable().References("odcs").RestrictOnDelete()
		table.ForeignID("from_odp_id").Nullable().References("odps").RestrictOnDelete()
		table.ForeignID("from_customer_id").Nullable().References("customers").RestrictOnDelete()
		table.ForeignID("to_sfp_id").Nullable().References("sfps").RestrictOnDelete()
		table.ForeignID("to_odc_id").Nullable().References("odcs").RestrictOnDelete()
		table.ForeignID("to_odp_id").Nullable().References("odps").RestrictOnDelete()
		table.ForeignID("to_customer_id").Nullable().References("customers").RestrictOnDelete()
		table.Text("geometry")
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
