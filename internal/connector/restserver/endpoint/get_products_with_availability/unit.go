package get_products_with_availability

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/catalog"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
)

type GetProductsWithAvailability struct{ catalog catalog.ICatalogOrchestrator }

func New(products catalog.ICatalogOrchestrator) (*GetProductsWithAvailability, error) {
	if products == nil {
		return nil, fmt.Errorf("missing product catalog: %w", model.ErrMissingDep)
	}
	return &GetProductsWithAvailability{products}, nil
}

func MustNew(products catalog.ICatalogOrchestrator) *GetProductsWithAvailability {
	endpoint, err := New(products)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (products *GetProductsWithAvailability) Endpoint(request *gin.Context) {
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	page, err := products.catalog.GetProductsWithAvailability(ctx, request.Request.URL.Query(), request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, page)
}
