package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Receipt struct {
	ID            int64           `json:"id"`
	InvoiceID     int64           `json:"invoice_id"`
	RecordedBy    *int64          `json:"recorded_by"`
	ReceiptNumber string          `json:"receipt_number"`
	Amount        numeric.Decimal `json:"amount"`
	ReceivedAt    time.Time       `json:"received_at"`
	PaymentMethod string          `json:"payment_method"`
	Reference     *string         `json:"reference"`
	Notes         *string         `json:"notes"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Invoice      *Invoice `json:"invoice,omitzero" model:"belongs_to"`
	RecordedUser *User    `json:"recorded_user,omitzero" model:"belongs_to,foreign_key=recorded_by"`
}
