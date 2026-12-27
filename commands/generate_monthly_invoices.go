package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/services"
)

type GenerateMonthlyInvoices struct{}

func (*GenerateMonthlyInvoices) Name() string { return "billing:generate-monthly-invoices" }
func (*GenerateMonthlyInvoices) Description() string {
	return "Generate invoices for subscribed customers this month"
}

func (*GenerateMonthlyInvoices) Run(ctx context.Context, c *console.Console) error {
	created, err := services.GenerateMonthlyInvoices(ctx)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("Generated %d invoice(s) for the current billing month.", created))
	return nil
}
