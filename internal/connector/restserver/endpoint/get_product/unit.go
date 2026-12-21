package getProduct

import (
	"context"
	"errors"
	"net/http"
	"time"

	"bff/internal/logic/catalog"
	"bff/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetProduct struct{ catalog catalog.ICatalogHandler }

func New(products catalog.ICatalogHandler) (*GetProduct, error) {
	if products == nil {
		return nil, model.ErrMissingDep
	}
	return &GetProduct{catalog: products}, nil
}

func MustNew(products catalog.ICatalogHandler) *GetProduct {
	handler, err := New(products)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *GetProduct) Endpoint(request *gin.Context) {
	id, err := uuid.Parse(request.Param("id"))
	if err != nil {
		request.JSON(http.StatusBadRequest, gin.H{"message": "Invalid product ID"})
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	result, err := handler.catalog.ListProductDetailed(ctx, id.String(), request.GetHeader("Authorization"))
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
	request.JSON(http.StatusOK, result)
}
