package getProducts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"bff/internal/logic/catalog"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
)

type GetProducts struct{ catalog catalog.ICatalogHandler }

func New(products catalog.ICatalogHandler) (*GetProducts, error) {
	if products == nil {
		return nil, fmt.Errorf("missing product catalog: %w", model.ErrMissingDep)
	}
	return &GetProducts{products}, nil
}

func MustNew(products catalog.ICatalogHandler) *GetProducts {
	endpoint, err := New(products)
	if err != nil {
		panic(err)
	}
	return endpoint
}

func (products *GetProducts) Endpoint(request *gin.Context) {
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	page, err := products.catalog.ListProductsWithAvailability(ctx, request.Request.URL.Query(), request.GetHeader("Authorization"))
	if err != nil {
		status := http.StatusBadGateway
		var upstream *model.UpstreamStatus
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			status = http.StatusGatewayTimeout
		case errors.As(err, &upstream) && upstream.Code >= 400 && upstream.Code < 500:
			status = upstream.Code
		}
		request.JSON(status, gin.H{"message": http.StatusText(status)})
		return
	}
	request.JSON(http.StatusOK, page)
}
