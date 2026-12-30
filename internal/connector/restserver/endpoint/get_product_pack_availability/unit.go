package get_product_pack_availability

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/catalog"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetProductPackAvailability struct{ catalog catalog.ICatalogOrchestrator }

func New(products catalog.ICatalogOrchestrator) (*GetProductPackAvailability, error) {
	if products == nil {
		return nil, fmt.Errorf("missing product catalog: %w", model.ErrMissingDep)
	}
	return &GetProductPackAvailability{products}, nil
}

func MustNew(products catalog.ICatalogOrchestrator) *GetProductPackAvailability {
	endpoint, err := New(products)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (products *GetProductPackAvailability) Endpoint(request *gin.Context) {
	packID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid pack ID")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	productPack, err := products.catalog.GetProductPacksWithAvailability(ctx, packID.String(), request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, productPack)
}
