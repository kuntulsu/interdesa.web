package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Metrics struct {
	Customers     int64 `json:"customers"`
	Subscriptions int64 `json:"subscriptions"`
	OpenInvoices  int64 `json:"open_invoices"`
	PaidThisMonth int64 `json:"paid_this_month"`
}

func Show(r *web.Request) *web.Response {
	metrics, err := db.SelectOne[Metrics](r, `SELECT
		(SELECT COUNT(*) FROM customers) AS customers,
		(SELECT COUNT(*) FROM subscriptions) AS subscriptions,
		(SELECT COUNT(*) FROM invoices i WHERE i.amount > COALESCE((SELECT SUM(rc.amount) FROM receipts rc WHERE rc.invoice_id=i.id), 0)) AS open_invoices,
		(SELECT COUNT(*) FROM receipts WHERE strftime('%Y-%m', received_at) = strftime('%Y-%m', 'now')) AS paid_this_month`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"metrics": metrics})
}
