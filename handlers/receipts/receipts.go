package receipts

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ReceiptView struct {
	ID               int64   `json:"id"`
	InvoiceID        int64   `json:"invoice_id"`
	ReceiptNumber    string  `json:"receipt_number"`
	Amount           string  `json:"amount"`
	ReceivedAt       string  `json:"received_at"`
	PaymentMethod    string  `json:"payment_method"`
	Reference        *string `json:"reference"`
	Notes            *string `json:"notes"`
	Operator         *string `json:"operator"`
	InvoiceNumber    string  `json:"invoice_number"`
	CustomerName     string  `json:"customer_name"`
	CustomerAddress  string  `json:"customer_address"`
	SubscriptionName string  `json:"subscription_name"`
}

func Show(r *web.Request) *web.Response {
	modelReceipt, err := model.FromRoute[models.Receipt](r, "receipt")
	if err != nil {
		return web.Fail(err)
	}
	receipt, err := db.SelectOne[ReceiptView](r, `SELECT rc.id,rc.invoice_id,rc.receipt_number,rc.amount,rc.received_at,rc.payment_method,rc.reference,rc.notes,u.name AS operator,i.invoice_number,i.customer_name,i.customer_address,i.subscription_name FROM receipts rc JOIN invoices i ON i.id=rc.invoice_id LEFT JOIN users u ON u.id=rc.recorded_by WHERE rc.id=?`, modelReceipt.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Billing/Receipts/Show", inertia.Props{"receipt": receipt})
}
