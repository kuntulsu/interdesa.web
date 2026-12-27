package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Invoice struct {
	ID               int64           `json:"id"`
	CustomerID       int64           `json:"customer_id"`
	InvoiceNumber    string          `json:"invoice_number"`
	BillingPeriod    time.Time       `json:"billing_period"`
	CustomerName     string          `json:"customer_name"`
	CustomerNik      string          `json:"customer_nik"`
	CustomerAddress  string          `json:"customer_address"`
	SubscriptionName string          `json:"subscription_name"`
	Amount           numeric.Decimal `json:"amount"`
	IssuedAt         time.Time       `json:"issued_at"`
	DueAt            time.Time       `json:"due_at"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	Customer *Customer `json:"customer,omitzero" model:"belongs_to"`
	Receipts []Receipt `json:"receipts,omitzero" model:"has_many"`
}
