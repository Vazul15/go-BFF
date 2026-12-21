package inventory

import (
	"time"

	"github.com/google/uuid"
)

type ReceiptItem struct {
	VariantID uuid.UUID `json:"variant_id" binding:"required"`
	Quantity  int64     `json:"quantity" binding:"gt=0"`
}

type CreateStockReceipt struct {
	TotalCost  int64         `json:"total_cost" binding:"gt=0"`
	Currency   string        `json:"currency" binding:"required,len=3,alpha"`
	ReceivedAt *time.Time    `json:"received_at,omitempty"`
	Items      []ReceiptItem `json:"items" binding:"required,min=1,dive"`
}

type ReceiptLine struct {
	ReceiptItem
	AllocatedCost int64 `json:"allocated_cost"`
}

type StockReceipt struct {
	PublicID   uuid.UUID     `json:"public_id"`
	TotalCost  int64         `json:"total_cost"`
	Currency   string        `json:"currency"`
	ReceivedAt time.Time     `json:"received_at"`
	CreatedAt  time.Time     `json:"created_at"`
	Items      []ReceiptLine `json:"items"`
}
