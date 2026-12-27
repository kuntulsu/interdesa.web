package services

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type billableCustomer struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Nik        string          `json:"nik"`
	Address    string          `json:"address"`
	Plan       string          `json:"plan"`
	PlanAmount numeric.Decimal `json:"price"`
}

func GenerateMonthlyInvoices(ctx context.Context) (int64, error) {
	wib := time.FixedZone("WIB", 7*60*60)
	now := time.Now().In(wib)
	period := now.Format("2006-01-01")
	month := now.Format("200601")
	due := now.Format("2006-01-") + "12"
	customers, err := db.Select[billableCustomer](ctx, `SELECT c.id,c.name,c.nik,c.address,s.name AS plan,s.price FROM customers c JOIN subscriptions s ON s.id=c.subscription_id ORDER BY c.id`)
	if err != nil {
		return 0, err
	}
	var created int64
	for _, customer := range customers {
		result, err := db.Exec(ctx, `INSERT OR IGNORE INTO invoices (customer_id,invoice_number,billing_period,customer_name,customer_nik,customer_address,subscription_name,amount,issued_at,due_at,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`, customer.ID, fmt.Sprintf("INV-%s-%06d", month, customer.ID), period, customer.Name, customer.Nik, customer.Address, customer.Plan, customer.PlanAmount, period, due)
		if err != nil {
			return created, err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return created, err
		}
		created += count
	}
	return created, nil
}
