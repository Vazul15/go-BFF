package receiving

import (
	"context"
	"errors"
	"net/http"
	"time"

	"bff/internal/logic/stockreceipt"
	"bff/internal/model"
	inventorymodel "bff/internal/model/inventory"

	"github.com/gin-gonic/gin"
)

type CreateStockReceipt struct{ receipts stockreceipt.IReceiptCreator }

func New(receipts stockreceipt.IReceiptCreator) (*CreateStockReceipt, error) {
	if receipts == nil {
		return nil, model.ErrMissingDep
	}
	return &CreateStockReceipt{receipts: receipts}, nil
}

func MustNew(receipts stockreceipt.IReceiptCreator) *CreateStockReceipt {
	handler, err := New(receipts)
	if err != nil {
		panic(err)
	}
	return handler
}

func (handler *CreateStockReceipt) Endpoint(request *gin.Context) {
	var receipt inventorymodel.CreateStockReceipt
	if err := request.ShouldBindJSON(&receipt); err != nil {
		request.JSON(400, gin.H{"message": "Invalid stock receipt"})
		return
	}
	ctx, cancel := context.WithTimeout(request.Request.Context(), 15*time.Second)
	defer cancel()
	result, err := handler.receipts.CreateStockReceipt(ctx, receipt, request.GetHeader("Authorization"))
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
	request.JSON(http.StatusCreated, result)
}
