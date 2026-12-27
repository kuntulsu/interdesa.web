package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReceiptsTable(ctx context.Context) error {
	return schema.Create(ctx, "receipts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("invoice_id").Constrained().RestrictOnDelete()
		table.String("receipt_number").Unique()
		table.Decimal("amount", 12, 2)
		table.DateTime("received_at")
		table.String("payment_method").Length(50)
		table.String("reference").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
