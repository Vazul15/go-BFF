package products

import (
	"context"
	"net/http"
	"net/url"

	"bff/internal/connector/restsender"
	"bff/internal/model"
	"bff/internal/model/product"
)

func (client *ProductsClient) GetProduct(ctx context.Context, productID string, authorization string) (product.Product, error) {
	address := client.productsURL + "/" + productID
	var prdDetailResp product.Product
	err := client.sender.Send(ctx, restsender.Request{Operation: "get_product", Method: http.MethodGet, URL: address, Authorization: authorization, ExpectedStatus: http.StatusOK}, &prdDetailResp)
	return prdDetailResp, err
}

func (client *ProductsClient) GetProducts(ctx context.Context, query url.Values, authorization string) (model.Page[product.ProductListItemDTO], error) {
	address := client.productsURL
	if encoded := query.Encode(); encoded != "" {
		address += "?" + encoded
	}
	var prdListResp model.Page[product.ProductListItemDTO]
	err := client.sender.Send(ctx, restsender.Request{Operation: "get_products", Method: http.MethodGet, URL: address, Authorization: authorization, ExpectedStatus: http.StatusOK}, &prdListResp)
	return prdListResp, err
}

func (client *ProductsClient) CreateProduct(ctx context.Context, productReq product.CreateProduct, authorization string) (product.Product, error) {
	var result product.Product
	err := client.sender.Send(ctx, restsender.Request{Operation: "create_product", Method: http.MethodPost, URL: client.productsURL, Authorization: authorization, Body: productReq, ExpectedStatus: http.StatusCreated}, &result)
	return result, err
}

func (client *ProductsClient) PutUpdateProduct(ctx context.Context, productID string, productReq product.UpdateProduct, authorization string) (product.Product, error) {
	var result product.Product
	address := client.productsURL + "/" + productID
	err := client.sender.Send(ctx, restsender.Request{Operation: "update_product", Method: http.MethodPut, URL: address, Authorization: authorization, Body: productReq, ExpectedStatus: http.StatusOK}, &result)
	return result, err
}
