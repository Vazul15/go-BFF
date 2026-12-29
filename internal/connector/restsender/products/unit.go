// Package products provides typed calls to the Products addin.
package products

import (
	"bff/internal/connector/restsender"
	"bff/internal/model"
)

type ProductsClient struct {
	sender           restsender.ISender
	productsURL      string
	adminProductsURL string
}

const (
	adminProductEndpoint  = "/api/products/admin"
	productsEndpoint       = "/api/products"
)

func New(sender restsender.ISender, baseURL string) (*ProductsClient, error) {
	if sender == nil {
		return nil, model.ErrMissingDep
	}
	base, err := restsender.BaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	return &ProductsClient{sender: sender, productsURL: base + productsEndpoint, adminProductsURL: base + adminProductEndpoint}, nil
}

func MustNew(sender restsender.ISender, baseURL string) *ProductsClient {
	client, err := New(sender, baseURL)
	if err != nil {
		panic(err)
	}
	return client
}
