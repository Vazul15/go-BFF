package inventory

import (
	"time"

	"github.com/google/uuid"
)

type ReceiptItem struct {
	PackID    uuid.UUID `json:"pack_id" binding:"required"`
	LotCode   string    `json:"lot_code" binding:"required"`
	ExpiresOn string    `json:"expires_on" binding:"required,datetime=2006-01-02"`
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
