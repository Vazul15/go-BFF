package put_product_pack

import (
	"context"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	productLogic "bff/internal/logic/product"
	"bff/internal/model"
	"bff/internal/model/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PutProductPack struct {
	products productLogic.IProductOrchestrator
}

func New(products productLogic.IProductOrchestrator) (*PutProductPack, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &PutProductPack{products: products}, nil
}

func MustNew(products productLogic.IProductOrchestrator) *PutProductPack {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *PutProductPack) Endpoint(request *gin.Context) {
	packID, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid pack ID")
		return
	}
	var update product.UpdateProductPack
	if err := request.ShouldBindJSON(&update); err != nil {
		endpoint.BadRequest(request, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	pack, err := handler.products.UpdateProductPack(ctx, packID.String(), update, request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, pack)
}
