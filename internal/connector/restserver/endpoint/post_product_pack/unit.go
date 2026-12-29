package post_product_pack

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
	"github.com/google/uuid"
)

type PostProductPack struct {
	product product_management.IProductOrchestrator
}

func New(productManager product_management.IProductOrchestrator) (*PostProductPack, error) {
	if productManager == nil {
		return nil, fmt.Errorf("missing product management: %w", model.ErrMissingDep)
	}
	return &PostProductPack{product: productManager}, nil
}

func MustNew(productManager product_management.IProductOrchestrator) *PostProductPack {
	endpoint, err := New(productManager)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (post *PostProductPack) Endpoint(request *gin.Context) {
	productID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "invalid product ID")
		return
	}
	var pack product.PackFields
	if err := request.ShouldBindJSON(&pack); err != nil {
		endpoint.BadRequest(request, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	created, err := post.product.CreateProductPack(ctx, productID.String(), pack, request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusCreated, created)
}
