package stockreceipt

import (
	"context"

	inventorymodel "bff/internal/model/inventory"
)

type IReceiptCreator interface {
	CreateStockReceipt(context.Context, inventorymodel.CreateStockReceipt, string) (inventorymodel.StockReceipt, error)
}

var _ IReceiptCreator = (*ReceiptCreator)(nil)
