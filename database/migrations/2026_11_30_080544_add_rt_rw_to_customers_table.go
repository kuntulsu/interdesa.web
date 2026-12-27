package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRTAndRWToCustomers(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.String("rt").Length(3).Default("001")
		table.String("rw").Length(3).Default("001")
	})
}
