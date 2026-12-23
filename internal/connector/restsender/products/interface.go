package products

import (
	"context"
	"net/url"

	"bff/internal/model"
	"bff/internal/model/product"
)

type IProductReader interface {
	GetProduct(context.Context, string, string) (product.Product, error)
	GetProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
}

type IProductHandler interface {
	IProductReader
	CreateProduct(context.Context, product.CreateProduct, string) (product.Product, error)
	PutUpdateProduct(context.Context, string, product.UpdateProduct, string) (product.Product, error)
}

var _ IProductHandler = (*ProductsClient)(nil)
