package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().RestrictOnDelete()
		table.String("invoice_number").Unique()
		table.Date("billing_period")
		table.String("customer_name")
		table.String("customer_nik").Length(16)
		table.Text("customer_address")
		table.String("subscription_name")
		table.Decimal("amount", 12, 2)
		table.Date("issued_at")
		table.Date("due_at")
		table.Timestamps()
		table.Unique("customer_id", "billing_period")
	})
}
