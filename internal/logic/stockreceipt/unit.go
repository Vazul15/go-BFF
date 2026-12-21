package stockreceipt

import (
	"context"

	"bff/internal/connector/restsender/inventory"
	"bff/internal/model"
	inventorymodel "bff/internal/model/inventory"
)

type ReceiptCreator struct{ writer inventory.IReceiptWriter }

func New(writer inventory.IReceiptWriter) (*ReceiptCreator, error) {
	if writer == nil {
		return nil, model.ErrMissingDep
	}
	return &ReceiptCreator{writer: writer}, nil
}

func MustNew(writer inventory.IReceiptWriter) *ReceiptCreator {
	creator, err := New(writer)
	if err != nil {
		panic(err)
	}
	return creator
}

func (creator *ReceiptCreator) CreateStockReceipt(ctx context.Context, receipt inventorymodel.CreateStockReceipt, authorization string) (inventorymodel.StockReceipt, error) {
	return creator.writer.CreateStockReceipt(ctx, receipt, authorization)
}
