package catalog

import (
	"bff/internal/model"
	catalogmodel "bff/internal/model/catalog"
	"bff/internal/model/product"
	"context"
	"net/url"
)

type ICatalogHandler interface {
	ListProductsWithAvailability(context.Context, url.Values, string) (catalogmodel.ProductWithAvailabilityList, error)
	ListProductDetailed(context.Context, string, string) (product.Product, error)
	ListProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error)
}
