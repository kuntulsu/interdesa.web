package models

import "time"

type SFP struct {
	ID         int64     `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	DeviceName *string   `json:"device_name"`
	PortName   *string   `json:"port_name"`
	Latitude   *float64  `json:"latitude"`
	Longitude  *float64  `json:"longitude"`
	Notes      *string   `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	ODCs []ODC `json:"odcs,omitzero" model:"has_many,foreign_key=parent_sfp_id"`
}

func (SFP) TableName() string { return "sfps" }

type ODC struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	ParentSFPID  *int64    `json:"parent_sfp_id" db:"parent_sfp_id"`
	ParentODCID  *int64    `json:"parent_odc_id" db:"parent_odc_id"`
	Latitude     *float64  `json:"latitude"`
	Longitude    *float64  `json:"longitude"`
	PortCapacity *int64    `json:"port_capacity"`
	Address      *string   `json:"address"`
	Notes        *string   `json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Children []ODC `json:"children,omitzero" model:"has_many,foreign_key=parent_odc_id"`
	ODPs     []ODP `json:"odps,omitzero" model:"has_many"`
}

func (ODC) TableName() string { return "odcs" }

type ODP struct {
	ID            int64     `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	SFPID         *int64    `json:"sfp_id" db:"sfp_id"`
	ODCID         *int64    `json:"odc_id" db:"odc_id"`
	Latitude      *float64  `json:"latitude"`
	Longitude     *float64  `json:"longitude"`
	PortCapacity  *int64    `json:"port_capacity"`
	SplitterRatio *string   `json:"splitter_ratio"`
	Address       *string   `json:"address"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Customers []Customer `json:"customers,omitzero" model:"has_many"`
}

func (ODP) TableName() string { return "odps" }

type NetworkLink struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	FromSFPID      *int64    `json:"from_sfp_id" db:"from_sfp_id"`
	FromODCID      *int64    `json:"from_odc_id" db:"from_odc_id"`
	FromODPID      *int64    `json:"from_odp_id" db:"from_odp_id"`
	FromCustomerID *int64    `json:"from_customer_id" db:"from_customer_id"`
	ToSFPID        *int64    `json:"to_sfp_id" db:"to_sfp_id"`
	ToODCID        *int64    `json:"to_odc_id" db:"to_odc_id"`
	ToODPID        *int64    `json:"to_odp_id" db:"to_odp_id"`
	ToCustomerID   *int64    `json:"to_customer_id" db:"to_customer_id"`
	Geometry       string    `json:"geometry"`
	Notes          *string   `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (NetworkLink) TableName() string { return "network_links" }
