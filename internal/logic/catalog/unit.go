package catalog

import (
	"errors"

	"bff/internal/connector/restsender/inventory"
	"bff/internal/connector/restsender/products"
)

type CatalogOrchestrator struct {
	productsHandler  products.IProductReader
	inventoryHandler inventory.IAvailabilityHandler
	inventorySlots   chan struct{}
}

const maxConcurrentInventoryRequests = 32

var _ ICatalogHandler = (*CatalogOrchestrator)(nil)

func New(products products.IProductReader, inventory inventory.IAvailabilityHandler) (*CatalogOrchestrator, error) {
	if products == nil || inventory == nil {
		return nil, errors.New("catalog: missing sender")
	}
	return &CatalogOrchestrator{productsHandler: products, inventoryHandler: inventory, inventorySlots: make(chan struct{}, maxConcurrentInventoryRequests)}, nil
}

func MustNew(products products.IProductReader, inventory inventory.IAvailabilityHandler) *CatalogOrchestrator {
	orchestrator, err := New(products, inventory)
	if err != nil {
		panic(err)
	}
	return orchestrator
}
