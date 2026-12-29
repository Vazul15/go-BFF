package inventory

import (
	inventoryapi "bff/internal/connector/restsender/inventory"
	"bff/internal/model"
)

type InventoryOrchestrator struct {
	handler inventoryapi.IInventoryHandler
}

func New(handler inventoryapi.IInventoryHandler) (*InventoryOrchestrator, error) {
	if handler == nil {
		return nil, model.ErrMissingDep
	}
	return &InventoryOrchestrator{handler: handler}, nil
}

func MustNew(handler inventoryapi.IInventoryHandler) *InventoryOrchestrator {
	orchestrator, err := New(handler)
	if err != nil {
		panic(err)
	}
	return orchestrator
}
