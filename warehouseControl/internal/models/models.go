package models

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleViewer  Role = "viewer"
	RoleAuditor Role = "auditor"
)

type User struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Name      string    `db:"name" json:"name"`
	Role      Role      `db:"role" json:"role"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Item struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	SKU         string    `db:"sku" json:"sku"`
	Quantity    int       `db:"quantity" json:"quantity"`
	ReservedQty int       `db:"reserved_qty" json:"reserved_qty"`
	Location    string    `db:"location" json:"location"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	CreatedBy   uuid.UUID `db:"created_by" json:"created_by"`
	UpdatedBy   uuid.UUID `db:"updated_by" json:"updated_by"`
}

type ItemHistory struct {
	ID        uuid.UUID `db:"id" json:"id"`
	ItemID    uuid.UUID `db:"item_id" json:"item_id"`
	ChangedBy uuid.UUID `db:"changed_by" json:"changed_by"`
	Action    string    `db:"action" json:"action"`
	Changes   string    `db:"changes" json:"changes"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type HistoryFilter struct {
	Action    string
	ChangedBy *uuid.UUID
	DateFrom  *time.Time
	DateTo    *time.Time
}


