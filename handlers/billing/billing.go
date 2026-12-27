package billing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type InvoiceRow struct {
	ID               int64           `json:"id"`
	InvoiceNumber    string          `json:"invoice_number"`
	CustomerName     string          `json:"customer_name"`
	CustomerAddress  string          `json:"customer_address"`
	SubscriptionName string          `json:"subscription_name"`
	BillingPeriod    string          `json:"billing_period"`
	Amount           numeric.Decimal `json:"amount"`
	Paid             numeric.Decimal `json:"paid"`
	Balance          numeric.Decimal `json:"balance"`
	IssuedAt         string          `json:"issued_at"`
	DueAt            string          `json:"due_at"`
	Status           string          `json:"status"`
}

type Filters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	search := strings.TrimSpace(filters.Search)
	pattern := "%" + search + "%"
	rows, err := db.Select[InvoiceRow](r, `SELECT i.id,i.invoice_number,i.customer_name,i.customer_address,i.subscription_name,i.billing_period,i.amount,COALESCE(SUM(rc.amount),0) AS paid,MAX(i.amount-COALESCE(SUM(rc.amount),0),0) AS balance,i.issued_at,i.due_at FROM invoices i LEFT JOIN receipts rc ON rc.invoice_id=i.id WHERE (?='' OR i.invoice_number LIKE ? COLLATE NOCASE OR i.customer_name LIKE ? COLLATE NOCASE) GROUP BY i.id ORDER BY i.billing_period DESC,i.id DESC LIMIT 100`, search, pattern, pattern)
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		rows[i].Status = status(rows[i].Balance, rows[i].Paid, rows[i].DueAt)
	}
	period := time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("2006-01") + "-01"
	stats, err := db.SelectOne[struct {
		MonthCount          int64 `json:"month_count"`
		WithoutSubscription int64 `json:"without_subscription"`
	}](r, `SELECT (SELECT COUNT(*) FROM invoices WHERE billing_period=?) AS month_count,(SELECT COUNT(*) FROM customers WHERE subscription_id IS NULL) AS without_subscription`, period)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Billing/Index", inertia.Props{"invoices": rows, "filters": filters, "stats": stats})
}

func Generate(r *web.Request) *web.Response {
	created, err := services.GenerateMonthlyInvoices(r)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", fmt.Sprintf("Generated %d invoice(s) for the current billing month.", created))
	return web.RedirectRoute("billing.index")
}

type InvoiceView struct {
	ID               int64           `json:"id"`
	InvoiceNumber    string          `json:"invoice_number"`
	CustomerID       int64           `json:"customer_id"`
	CustomerName     string          `json:"customer_name"`
	CustomerAddress  string          `json:"customer_address"`
	SubscriptionName string          `json:"subscription_name"`
	BillingPeriod    string          `json:"billing_period"`
	Amount           numeric.Decimal `json:"amount"`
	Paid             numeric.Decimal `json:"paid"`
	Balance          numeric.Decimal `json:"balance"`
	IssuedAt         string          `json:"issued_at"`
	DueAt            string          `json:"due_at"`
}
type ReceiptRow struct {
	ID            int64           `json:"id"`
	ReceiptNumber string          `json:"receipt_number"`
	Amount        numeric.Decimal `json:"amount"`
	ReceivedAt    string          `json:"received_at"`
	PaymentMethod string          `json:"payment_method"`
	Reference     *string         `json:"reference"`
	Notes         *string         `json:"notes"`
	Operator      *string         `json:"operator"`
}

func ShowInvoice(r *web.Request) *web.Response {
	modelInvoice, err := model.FromRoute[models.Invoice](r, "invoice")
	if err != nil {
		return web.Fail(err)
	}
	invoice, err := invoiceFor(r, modelInvoice.ID)
	if err != nil {
		return web.Fail(err)
	}
	receipts, err := db.Select[ReceiptRow](r, `SELECT rc.id,rc.receipt_number,rc.amount,rc.received_at,rc.payment_method,rc.reference,rc.notes,u.name AS operator FROM receipts rc LEFT JOIN users u ON u.id=rc.recorded_by WHERE rc.invoice_id=? ORDER BY rc.received_at DESC,rc.id DESC`, invoice.ID)
	if err != nil {
		return web.Fail(err)
	}
	var total numeric.Decimal
	for _, receipt := range receipts {
		total = total.Add(receipt.Amount)
	}
	invoice.Paid = total
	invoice.Balance = invoice.Amount.Sub(total)
	if invoice.Balance.Sign() < 0 {
		invoice.Balance = numeric.Decimal{}
	}
	query := struct {
		Print string `json:"print"`
	}{}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	printOnly := query.Print == "1"
	return inertia.Render("Billing/Invoices/Show", inertia.Props{"invoice": invoice, "receipts": receipts, "payment_status": status(invoice.Balance, invoice.Paid, invoice.DueAt), "print_only": printOnly})
}

type PaymentForm struct {
	Amount        numeric.Decimal `json:"amount"`
	PaymentMethod string          `json:"payment_method"`
	Reference     string          `json:"reference"`
	Notes         string          `json:"notes"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required), rule.Field(&f.PaymentMethod, rule.Required), rule.Field(&f.Reference, rule.Max(255)), rule.Field(&f.Notes, rule.Max(2000)))
}

func RecordPayment(r *web.Request) *web.Response {
	invoice, err := model.FromRoute[models.Invoice](r, "invoice")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Amount.Sign() <= 0 || (form.PaymentMethod != "Cash" && form.PaymentMethod != "Bank transfer" && form.PaymentMethod != "Other") {
		return web.Fail(fmt.Errorf("enter a positive payment and choose a valid payment method"))
	}
	var token [5]byte
	if _, err := rand.Read(token[:]); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(fmt.Errorf("authenticated user is missing"))
	}
	receipt := models.Receipt{InvoiceID: invoice.ID, RecordedBy: &user.ID, ReceiptNumber: "RCP-" + time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(token[:])), Amount: form.Amount, ReceivedAt: time.Now().In(time.FixedZone("WIB", 7*60*60)), PaymentMethod: form.PaymentMethod}
	if form.Reference != "" {
		receipt.Reference = &form.Reference
	}
	if form.Notes != "" {
		receipt.Notes = &form.Notes
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		amount, err := db.SelectOne[numeric.Decimal](ctx, "SELECT amount FROM invoices WHERE id=?", invoice.ID)
		if err != nil {
			return err
		}
		paid, err := db.SelectOne[numeric.Decimal](ctx, "SELECT COALESCE(SUM(amount),0) FROM receipts WHERE invoice_id=?", invoice.ID)
		if err != nil {
			return err
		}
		if form.Amount.Cmp(amount.Sub(paid)) > 0 {
			return fmt.Errorf("payment exceeds the remaining invoice balance")
		}
		return model.Create(ctx, &receipt)
	}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Payment recorded. The receipt is ready.")
	return web.RedirectRoute("billing.receipts.show", "receipt", receipt.ID)
}

func invoiceFor(r *web.Request, id int64) (InvoiceView, error) {
	return db.SelectOne[InvoiceView](r, `SELECT i.id,i.invoice_number,i.customer_id,i.customer_name,i.customer_address,i.subscription_name,i.billing_period,i.amount,COALESCE((SELECT SUM(rc.amount) FROM receipts rc WHERE rc.invoice_id=i.id),0) AS paid,MAX(i.amount-COALESCE((SELECT SUM(rc.amount) FROM receipts rc WHERE rc.invoice_id=i.id),0),0) AS balance,i.issued_at,i.due_at FROM invoices i WHERE i.id=?`, id)
}
func status(balance, paid numeric.Decimal, due string) string {
	if balance.Sign() <= 0 {
		return "paid"
	}
	if paid.Sign() > 0 {
		return "partial"
	}
	if due < time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02") {
		return "overdue"
	}
	return "unpaid"
}
