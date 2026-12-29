package catalog

import (
	catalogmodel "bff/internal/model/catalog"
	"context"
	"net/url"
)

type ICatalogOrchestrator interface {
	ListProductsWithAvailability(context.Context, url.Values, string) (catalogmodel.ProductWithAvailabilityList, error)
}

var _ ICatalogOrchestrator = (*CatalogOrchestrator)(nil)