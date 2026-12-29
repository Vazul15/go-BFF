package delete_product_pack

import (
	"context"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/product_management"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DeleteProductPack struct {
	products product_management.IProductOrchestrator
}

func New(products product_management.IProductOrchestrator) (*DeleteProductPack, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &DeleteProductPack{products: products}, nil
}

func MustNew(products product_management.IProductOrchestrator) *DeleteProductPack {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *DeleteProductPack) Endpoint(request *gin.Context) {
	packID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid pack ID")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	if err := handler.products.DeleteProductPack(ctx, packID.String(), request.GetHeader("Authorization")); err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.Status(http.StatusNoContent)
}
