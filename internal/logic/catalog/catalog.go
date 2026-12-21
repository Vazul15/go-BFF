package catalog

import (
	"context"
	"log/slog"
	"net/url"
	"sync"
	"time"

	"bff/internal/model"
	catalogmodel "bff/internal/model/catalog"
	"bff/internal/model/product"
)

func (catalog *CatalogOrchestrator) ListProductsWithAvailability(ctx context.Context, query url.Values, authorization string) (catalogmodel.ProductWithAvailabilityList, error) {
	products, err := catalog.productsHandler.GetProducts(ctx, query, authorization)
	if err != nil {
		return catalogmodel.ProductWithAvailabilityList{}, err
	}
	prdcResp := catalogmodel.ProductWithAvailabilityList{
		Items:      make([]catalogmodel.ProductWithAvailability, len(products.Items)),
		Page:       products.Page,
		Limit:      products.Limit,
		Total:      products.Total,
		TotalPages: products.TotalPages,
		HasNext:    products.HasNext,
	}
	inventoryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var workers sync.WaitGroup
	for index, product := range products.Items {
		prdcResp.Items[index].ProductListItemDTO = product
		workers.Go(func() {
			select {
			case catalog.inventorySlots <- struct{}{}:
				defer func() { <-catalog.inventorySlots }()
			case <-inventoryCtx.Done():
				return
			}
			if inventoryCtx.Err() != nil {
				return
			}
			availability, err := catalog.inventoryHandler.GetAvailability(inventoryCtx, product.PublicID, authorization)
			if err != nil {
				if inventoryCtx.Err() == nil {
					slog.WarnContext(ctx, "inventory availability unavailable", "product_id", product.PublicID)
				}
				return
			}
			prdcResp.Items[index].Availability = availability
		})
	}
	workers.Wait()
	return prdcResp, ctx.Err()
}

func (catalog *CatalogOrchestrator) ListProductDetailed(ctx context.Context, productID, authorization string) (product.Product, error) {
	return catalog.productsHandler.GetProduct(ctx, productID, authorization)
}

func (catalog *CatalogOrchestrator) ListProducts(ctx context.Context, query url.Values, authorization string) (model.Page[product.ProductListItemDTO], error) {
	return catalog.productsHandler.GetProducts(ctx, query, authorization)
}
