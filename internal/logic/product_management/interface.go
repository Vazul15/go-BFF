package product_management

import (
	"context"
	"net/url"

	"bff/internal/model"
	"bff/internal/model/product"
)

type IProductReader interface {
	GetProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
	GetAdminProduct(context.Context, string, string) (product.Product, error)
	GetAdminProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
	GetProduct(context.Context, string, string) (product.Product, error)
}

type IProductOrchestrator interface {
	IProductReader
	CreateProduct(ctx context.Context, productReq product.CreateProduct, authHeader string) (product.Product, error)
	CreateProductPack(context.Context, string, product.PackFields, string) (product.ProductPack, error)
	UpdateProduct(ctx context.Context, productID string, productReq product.UpdateProduct, authHeader string) (product.Product, error)
	UpdateProductPack(context.Context, string, product.UpdateProductPack, string) (product.ProductPack, error)
	DeleteProductPack(context.Context, string, string) error
	DeleteProduct(context.Context, string, string) error
}

var _ IProductOrchestrator = (*ProductOrchestrator)(nil)
