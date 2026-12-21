package inventory

import (
	inventorymodel "bff/internal/model/inventory"
	"context"

	"github.com/google/uuid"
)

type IAvailabilityHandler interface {
	GetAvailability(context.Context, uuid.UUID, string) (*int, error)
}
type IReceiptWriter interface {
	CreateStockReceipt(context.Context, inventorymodel.CreateStockReceipt, string) (inventorymodel.StockReceipt, error)
}

var _ IAvailabilityHandler = (*InventoryClient)(nil)
var _ IReceiptWriter = (*InventoryClient)(nil)
