package getProduct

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

type GetProduct struct {
	reader product_management.IProductReader
}

func New(products product_management.IProductReader) (*GetProduct, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &GetProduct{reader: products}, nil
}

func MustNew(products product_management.IProductReader) *GetProduct {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *GetProduct) Endpoint(request *gin.Context) {
	id, err := uuid.Parse(request.Param("public_id"))
	if err != nil {
		endpoint.BadRequest(request, "Invalid product ID")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	result, err := handler.reader.GetAdminProduct(ctx, id.String(), request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, result)
}
