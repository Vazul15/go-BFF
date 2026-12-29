package product_management

import (
	"bff/internal/connector/restsender/products"
	"errors"
)

type ProductOrchestrator struct {
	productHandler products.IProductHandler
}

func New(sender products.IProductHandler) (*ProductOrchestrator, error) {
	if sender == nil {
		return nil, errors.New("missing dependency: ")
	}
	return &ProductOrchestrator{
		productHandler: sender,
	}, nil
}

func MustNew(sender products.IProductHandler) *ProductOrchestrator {
	orchestrator, err := New(sender)
	if err != nil {
		panic("failed to create ProductOrchestrator")
	}
	return orchestrator
}