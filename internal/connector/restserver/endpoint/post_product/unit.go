package post_product

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/product_management"
	"bff/internal/model"
	"bff/internal/model/product"

	"github.com/gin-gonic/gin"
)

type PostProduct struct {
	product product_management.IProductOrchestrator
}

func New(productManager product_management.IProductOrchestrator) (*PostProduct, error) {
	if productManager == nil {
		return nil, fmt.Errorf("missing product management: %w", model.ErrMissingDep)
	}
	return &PostProduct{product: productManager}, nil
}

func MustNew(productManager product_management.IProductOrchestrator) *PostProduct {
	endpoint, err := New(productManager)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (post *PostProduct) Endpoint(request *gin.Context) {
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()

	var productReq product.CreateProduct
	if err := request.ShouldBindJSON(&productReq); err != nil {
		endpoint.BadRequest(request, "invalid request body")
		return
	}

	created, err := post.product.CreateProduct(ctx, productReq, request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, created)
}
