// Package inventory provides typed calls to the Inventory addin.
package inventory

import (
	"bff/internal/connector/restsender"
	"bff/internal/model"
)

type InventoryClient struct {
	sender              restsender.ISender
	availabilityURL     string
	packAvailabilityURL string
	receiptURL          string
}

func New(sender restsender.ISender, baseURL string) (*InventoryClient, error) {
	if sender == nil {
		return nil, model.ErrMissingDep
	}
	base, err := restsender.BaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	return &InventoryClient{sender: sender, availabilityURL: base + "/api/inventory/availability/products/", packAvailabilityURL: base + "/api/inventory/availability/packs/", receiptURL: base + "/api/inventory/stock-receipts"}, nil
}

func MustNew(sender restsender.ISender, baseURL string) *InventoryClient {
	client, err := New(sender, baseURL)
	if err != nil {
		panic(err)
	}
	return client
}
