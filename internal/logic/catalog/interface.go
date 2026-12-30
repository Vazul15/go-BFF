package catalog

import (
	catalogmodel "bff/internal/model/catalog"
	"context"
	"net/url"
)

type ICatalogOrchestrator interface {
	GetProductsWithAvailability(context.Context, url.Values, string) (catalogmodel.ProductWithAvailabilityList, error)
	GetProductPacksWithAvailability(context.Context, string, string) (catalogmodel.ProductPackWithAvailability, error)
}

var _ ICatalogOrchestrator = (*CatalogOrchestrator)(nil)
