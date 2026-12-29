package post_stock_receipt

import (
	"context"
	"net/http"
	"time"

	"bff/internal/connector/restserver/endpoint"
	"bff/internal/logic/inventory"
	"bff/internal/model"
	inventorymodel "bff/internal/model/inventory"

	"github.com/gin-gonic/gin"
)

type PostStockReceipt struct{ receipts inventory.IReceiptCreator }

func New(receipts inventory.IReceiptCreator) (*PostStockReceipt, error) {
	if receipts == nil {
		return nil, model.ErrMissingDep
	}
	return &PostStockReceipt{receipts: receipts}, nil
}

func MustNew(receipts inventory.IReceiptCreator) *PostStockReceipt {
	handler, err := New(receipts)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *PostStockReceipt) Endpoint(request *gin.Context) {
	var receipt inventorymodel.CreateStockReceipt
	if err := request.ShouldBindJSON(&receipt); err != nil {
		endpoint.BadRequest(request, "Invalid stock receipt")
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	result, err := handler.receipts.CreateStockReceipt(ctx, receipt, request.GetHeader("Authorization"))
	if err != nil {
		endpoint.RespondError(request, err)
		return
	}
	request.JSON(http.StatusCreated, result)
}
