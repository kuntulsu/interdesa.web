package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRecordedByToReceipts(ctx context.Context) error {
	return schema.Alter(ctx, "receipts", func(table *schema.Blueprint) {
		table.ForeignID("recorded_by").Nullable().References("users").NullOnDelete()
	})
}
