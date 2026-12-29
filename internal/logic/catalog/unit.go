package catalog

import (
	"errors"

	"bff/internal/logic/inventory"
	"bff/internal/logic/product_management"
)

type CatalogOrchestrator struct {
	productsHandler  product_management.IProductReader
	inventoryHandler inventory.IAvailabilityReader
	inventorySlots   chan struct{}
}

const maxConcurrentInventoryRequests = 32

func New(products product_management.IProductReader, inventory inventory.IAvailabilityReader) (*CatalogOrchestrator, error) {
	if products == nil || inventory == nil {
		return nil, errors.New("catalog: missing product or inventory logic")
	}
	return &CatalogOrchestrator{productsHandler: products, inventoryHandler: inventory, inventorySlots: make(chan struct{}, maxConcurrentInventoryRequests)}, nil
}

func MustNew(products product_management.IProductReader, inventory inventory.IAvailabilityReader) *CatalogOrchestrator {
	orchestrator, err := New(products, inventory)
	if err != nil {
		panic(err)
	}
	return orchestrator
}
