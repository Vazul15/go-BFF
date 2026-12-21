package inventory

import (
	"context"
	"errors"
	"net/http"

	"bff/internal/connector/restsender"
	"bff/internal/model"
	inventorymodel "bff/internal/model/inventory"

	"github.com/google/uuid"
)

func (client *InventoryClient) CreateStockReceipt(ctx context.Context, receipt inventorymodel.CreateStockReceipt, authorization string) (inventorymodel.StockReceipt, error) {
	var result inventorymodel.StockReceipt
	err := client.sender.Send(ctx, restsender.Request{Operation: "create_stock_receipt", Method: http.MethodPost, URL: client.receiptURL, Authorization: authorization, Body: receipt, ExpectedStatus: http.StatusCreated}, &result)
	return result, err
}

func (client *InventoryClient) GetAvailability(ctx context.Context, productID uuid.UUID, authorization string) (*int, error) {
	var stock inventorymodel.AvailabilityResponse
	err := client.sender.Send(ctx, restsender.Request{Operation: "availability", Method: http.MethodGet, URL: client.availabilityURL + productID.String(), Authorization: authorization, ExpectedStatus: http.StatusOK}, &stock)
	var upstream *model.UpstreamStatus
	if errors.As(err, &upstream) && upstream.Code == http.StatusNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if stock.ProductPublicID != productID || stock.Availability == nil {
		return nil, errors.New("inventory returned invalid product availability")
	}
	return stock.Availability, nil
}
