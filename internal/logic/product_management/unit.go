package product_management

import "bff/internal/connector/restsender/products"

type ProductOrchestrator struct {
	sender products.IProductHandler
}

func NewProductOrchestrator(sender products.IProductHandler) *ProductOrchestrator {
	return &ProductOrchestrator{
		sender: sender,
	}
}

func MustNewProductOrchestrator(sender products.IProductHandler) *ProductOrchestrator {
	
	return NewProductOrchestrator(sender)
}