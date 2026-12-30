// Package inventory handles stock receipts and availability lookups.
package inventory

import (
	"context"

	inventorymodel "bff/internal/model/inventory"

	"github.com/google/uuid"
)

func (orch *InventoryOrchestrator) GetAvailability(ctx context.Context, productID uuid.UUID, authorization string) (*int, error) {
	return orch.handler.GetAvailability(ctx, productID, authorization)
}

func (orch *InventoryOrchestrator) GetPackAvailability(ctx context.Context, packID uuid.UUID, authorization string) (*int, error) {
	return orch.handler.GetPackAvailability(ctx, packID, authorization)
}

func (orch *InventoryOrchestrator) CreateStockReceipt(ctx context.Context, receipt inventorymodel.CreateStockReceipt, authorization string) (inventorymodel.StockReceipt, error) {
	return orch.handler.CreateStockReceipt(ctx, receipt, authorization)
}
