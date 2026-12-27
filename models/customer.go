package models

import "time"

type Customer struct {
	ID                int64      `json:"id"`
	Nik               string     `json:"nik"`
	Name              string     `json:"name"`
	Address           string     `json:"address"`
	Phone             string     `json:"phone"`
	RadiusID          *int64     `json:"radius_id"`
	RT                string     `json:"rt"`
	RW                string     `json:"rw"`
	SubscriptionID    *int64     `json:"subscription_id"`
	ODPID             *int64     `json:"odp_id" db:"odp_id"`
	ODPPort           *string    `json:"odp_port" db:"odp_port"`
	Latitude          *float64   `json:"latitude"`
	Longitude         *float64   `json:"longitude"`
	SuspendedAt       *time.Time `json:"suspended_at"`
	ManualSuspendedAt *time.Time `json:"manual_suspended_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Subscription *Subscription `json:"subscription,omitzero" model:"belongs_to"`
	RadiusCheck  *RadiusCheck  `json:"radius_check,omitzero" model:"belongs_to,foreign_key=radius_id"`
	ODP          *ODP          `json:"odp,omitzero" model:"belongs_to"`
}
