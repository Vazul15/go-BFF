package products

import (
	"context"
	"net/url"

	"bff/internal/model"
	"bff/internal/model/product"
)

type IProductReader interface {
	GetProduct(context.Context, string, string) (product.Product, error)
	GetAdminProduct(context.Context, string, string) (product.Product, error)
	GetProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
	GetAdminProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
	GetAdminProductPacks(context.Context, string, string) (product.ProductPack, error)
}

type IProductHandler interface {
	IProductReader
	CreateProductPack(context.Context, string, product.PackFields, string) (product.ProductPack, error)
	CreateProduct(context.Context, product.CreateProduct, string) (product.Product, error)
	UpdateProduct(context.Context, string, product.UpdateProduct, string) (product.Product, error)
	UpdateProductPack(context.Context, string, product.UpdateProductPack, string) (product.ProductPack, error)
	DeleteProduct(context.Context, string, string) error
	DeleteProductPack(context.Context, string, string) error
}

var _ IProductHandler = (*ProductsClient)(nil)
