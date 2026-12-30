package inventory

import (
	"context"

	inventorymodel "bff/internal/model/inventory"
	"github.com/google/uuid"
)

type IAvailabilityReader interface {
	GetAvailability(context.Context, uuid.UUID, string) (*int, error)
	GetPackAvailability(context.Context, uuid.UUID, string) (*int, error)
}

type IReceiptCreator interface {
	CreateStockReceipt(context.Context, inventorymodel.CreateStockReceipt, string) (inventorymodel.StockReceipt, error)
}

type IInventoryOrchestrator interface {
	IAvailabilityReader
	IReceiptCreator
}

var _ IInventoryOrchestrator = (*InventoryOrchestrator)(nil)
