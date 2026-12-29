// Package delete_product handles admin product deletion.
package delete_product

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

type DeleteProduct struct {
	products product_management.IProductOrchestrator
}

func New(products product_management.IProductOrchestrator) (*DeleteProduct, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &DeleteProduct{products: products}, nil
}

func MustNew(products product_management.IProductOrchestrator) *DeleteProduct {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *DeleteProduct) Endpoint(request *gin.Context) {
	publicID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid product ID")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	if err := handler.products.DeleteProduct(ctx, publicID.String(), request.GetHeader("Authorization")); err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.Status(http.StatusNoContent)
}
