package catalog

import (
	"context"
	"log/slog"
	"net/url"
	"sync"
	"time"

	catalogmodel "bff/internal/model/catalog"
)

func (catalog *CatalogOrchestrator) GetProductsWithAvailability(ctx context.Context, query url.Values, authorization string) (catalogmodel.ProductWithAvailabilityList, error) {
	products, err := catalog.productsHandler.GetAdminProducts(ctx, query, authorization)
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
			if ctx.Err() != nil || inventoryCtx.Err() != nil {
				return
			}
			availability, err := catalog.inventoryHandler.GetAvailability(inventoryCtx, product.PublicID, "")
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

func (catalog *CatalogOrchestrator) GetProductPacksWithAvailability(ctx context.Context, packID, authorization string) (catalogmodel.ProductPackWithAvailability, error) {
	pack, err := catalog.productsHandler.GetAdminProductPacks(ctx, packID, authorization)
	if err != nil {
		return catalogmodel.ProductPackWithAvailability{}, err
	}
	result := catalogmodel.ProductPackWithAvailability{ProductPack: pack}
	inventoryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	select {
	case catalog.inventorySlots <- struct{}{}:
		defer func() { <-catalog.inventorySlots }()
	case <-inventoryCtx.Done():
		return result, ctx.Err()
	}
	if inventoryCtx.Err() != nil {
		return result, ctx.Err()
	}
	availability, err := catalog.inventoryHandler.GetPackAvailability(inventoryCtx, pack.PublicID, "")
	if err == nil {
		result.Availability = availability
	} else if inventoryCtx.Err() == nil {
		slog.WarnContext(ctx, "inventory availability unavailable", "product_pack_id", pack.PublicID)
	}
	return result, ctx.Err()
}
