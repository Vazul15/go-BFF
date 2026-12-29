package product_management

import (
	"context"
	"net/url"

	"bff/internal/model"
	"bff/internal/model/product"
)

func (prdOrch *ProductOrchestrator) GetProduct(ctx context.Context, productID, authHeader string) (product.Product, error) {
	return prdOrch.productHandler.GetProduct(ctx, productID, authHeader)
}

func (prdOrch *ProductOrchestrator) GetProducts(ctx context.Context, query url.Values, authHeader string) (model.Page[product.ProductListItemDTO], error) {
	return prdOrch.productHandler.GetProducts(ctx, query, authHeader)
}

func (prdOrch *ProductOrchestrator) GetAdminProduct(ctx context.Context, productID, authHeader string) (product.Product, error) {
	return prdOrch.productHandler.GetAdminProduct(ctx, productID, authHeader)
}

func (prdOrch *ProductOrchestrator) GetAdminProducts(ctx context.Context, query url.Values, authHeader string) (model.Page[product.ProductListItemDTO], error) {
	return prdOrch.productHandler.GetAdminProducts(ctx, query, authHeader)
}

func (prdOrch *ProductOrchestrator) CreateProductPack(ctx context.Context, productID string, pack product.PackFields, authHeader string) (product.ProductPack, error) {
	return prdOrch.productHandler.CreateProductPack(ctx, productID, pack, authHeader)
}

func (prdOrch *ProductOrchestrator) CreateProduct(ctx context.Context, productreq product.CreateProduct, authHeader string) (product.Product, error) {
	productResp, err := prdOrch.productHandler.CreateProduct(ctx, productreq, authHeader)
	if err != nil {
		return product.Product{}, err
	}
	return productResp, nil
}

func (prdOrch *ProductOrchestrator) DeleteProduct(ctx context.Context, productID, authHeader string) error {
	return prdOrch.productHandler.DeleteProduct(ctx, productID, authHeader)
}

func (prdOrch *ProductOrchestrator) UpdateProduct(ctx context.Context, productID string, productreq product.UpdateProduct, authHeader string) (product.Product, error) {
	productResp, err := prdOrch.productHandler.UpdateProduct(ctx, productID, productreq, authHeader)
	if err != nil {
		return product.Product{}, err
	}
	return productResp, nil
}
