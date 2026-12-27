package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Subscription struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Price           numeric.Decimal `json:"price"`
	MikroTikProfile string          `json:"mikrotik_profile" db:"mikrotik_profile"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Customers []Customer `json:"customers,omitzero" model:"has_many"`
}
