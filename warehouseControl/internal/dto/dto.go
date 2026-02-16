package dto

import (
	"time"

	"github.com/google/uuid"
)


type CreateItemRequest struct {
	Name     string `json:"name" validate:"required,min=1,max=255"`
	SKU      string `json:"sku" validate:"required,min=1,max=50"`
	Quantity int    `json:"quantity" validate:"required,min=0"`
	Location string `json:"location" validate:"required,min=1,max=255"`
}

type UpdateItemRequest struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	SKU      *string `json:"sku,omitempty" validate:"omitempty,min=1,max=50"`
	Quantity *int    `json:"quantity,omitempty" validate:"omitempty,min=0"`
	Location *string `json:"location,omitempty" validate:"omitempty,min=1,max=255"`
}

type ItemHistoryResponse struct {
	ID        uuid.UUID `json:"id"`
	ItemID    uuid.UUID `json:"item_id"`
	ChangedBy uuid.UUID `json:"changed_by"`
	Action    string    `json:"action"`
	Changes   string    `json:"changes"`
	CreatedAt time.Time `json:"created_at"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}


