package getProducts

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/product_management"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
)

type GetProducts struct {
	reader product_management.IProductReader
}

func New(products product_management.IProductReader) (*GetProducts, error) {
	if products == nil {
		return nil, fmt.Errorf("missing product reader: %w", model.ErrMissingDep)
	}
	return &GetProducts{products}, nil
}

func MustNew(products product_management.IProductReader) *GetProducts {
	endpoint, err := New(products)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (products *GetProducts) Endpoint(request *gin.Context) {
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	page, err := products.reader.GetProducts(ctx, request.Request.URL.Query(), request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusOK, page)
}
