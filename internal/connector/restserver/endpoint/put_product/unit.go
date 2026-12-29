// Package put_product handles admin product updates.
package put_product

import (
	"context"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/product_management"
	"bff/internal/model"
	"bff/internal/model/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PutProduct struct {
	products product_management.IProductOrchestrator
}

func New(products product_management.IProductOrchestrator) (*PutProduct, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &PutProduct{products: products}, nil
}

func MustNew(products product_management.IProductOrchestrator) *PutProduct {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *PutProduct) Endpoint(request *gin.Context) {
	publicID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid product ID")
		return
	}
	var update product.UpdateProduct
	if err := request.ShouldBindJSON(&update); err != nil {
		endpoint.BadRequest(request, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	updated, err := handler.products.UpdateProduct(ctx, publicID.String(), update, request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, updated)
}
