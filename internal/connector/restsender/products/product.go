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

func (client *ProductsClient) GetAdminProduct(ctx context.Context, productID string, authorization string) (product.Product, error) {
	address := client.adminProductsURL + "/" + productID
	var prdDetailResp product.Product
	err := client.sender.Send(ctx, restsender.Request{Operation: "get_admin_product", Method: http.MethodGet, URL: address, Authorization: authorization, ExpectedStatus: http.StatusOK}, &prdDetailResp)
	return prdDetailResp, err
}

func (client *ProductsClient) GetAdminProducts(ctx context.Context, query url.Values, authorization string) (model.Page[product.ProductListItemDTO], error) {
	address := client.adminProductsURL
	if encoded := query.Encode(); encoded != "" {
		address += "?" + encoded
	}
	var prdListResp model.Page[product.ProductListItemDTO]
	err := client.sender.Send(ctx, restsender.Request{Operation: "get_admin_products", Method: http.MethodGet, URL: address, Authorization: authorization, ExpectedStatus: http.StatusOK}, &prdListResp)
	return prdListResp, err
}

func (client *ProductsClient) GetAdminProductPacks(ctx context.Context, packID string, authorization string) (product.ProductPack, error) {
	address := client.adminProductsURL + "/packs/" + packID
	var result product.ProductPack
	err := client.sender.Send(ctx, restsender.Request{Operation: "get_admin_product_pack", Method: http.MethodGet, URL: address, Authorization: authorization, ExpectedStatus: http.StatusOK}, &result)
	return result, err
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

func (client *ProductsClient) CreateProductPack(ctx context.Context, productID string, pack product.PackFields, authorization string) (product.ProductPack, error) {
	var result product.ProductPack
	err := client.sender.Send(ctx, restsender.Request{Operation: "create_product_pack", Method: http.MethodPost, URL: client.adminProductsURL + "/" + productID + "/packs", Authorization: authorization, Body: pack, ExpectedStatus: http.StatusCreated}, &result)
	return result, err
}

func (client *ProductsClient) UpdateProductPack(ctx context.Context, packID string, update product.UpdateProductPack, authorization string) (product.ProductPack, error) {
	var result product.ProductPack
	err := client.sender.Send(ctx, restsender.Request{Operation: "update_product_pack", Method: http.MethodPut, URL: client.adminProductsURL + "/packs/" + packID, Authorization: authorization, Body: update, ExpectedStatus: http.StatusOK}, &result)
	return result, err
}

func (client *ProductsClient) DeleteProductPack(ctx context.Context, packID, authorization string) error {
	return client.sender.Send(ctx, restsender.Request{Operation: "delete_product_pack", Method: http.MethodDelete, URL: client.adminProductsURL + "/packs/" + packID, Authorization: authorization, ExpectedStatus: http.StatusNoContent}, nil)
}

func (client *ProductsClient) CreateProduct(ctx context.Context, productReq product.CreateProduct, authorization string) (product.Product, error) {
	var result product.Product
	err := client.sender.Send(ctx, restsender.Request{Operation: "create_product", Method: http.MethodPost, URL: client.adminProductsURL, Authorization: authorization, Body: productReq, ExpectedStatus: http.StatusCreated}, &result)
	return result, err
}

func (client *ProductsClient) DeleteProduct(ctx context.Context, productID, authorization string) error {
	return client.sender.Send(ctx, restsender.Request{Operation: "delete_product", Method: http.MethodDelete, URL: client.adminProductsURL + "/" + productID, Authorization: authorization, ExpectedStatus: http.StatusNoContent}, nil)
}

func (client *ProductsClient) UpdateProduct(ctx context.Context, productID string, productReq product.UpdateProduct, authorization string) (product.Product, error) {
	var result product.Product
	address := client.adminProductsURL + "/" + productID
	err := client.sender.Send(ctx, restsender.Request{Operation: "update_product", Method: http.MethodPut, URL: address, Authorization: authorization, Body: productReq, ExpectedStatus: http.StatusOK}, &result)
	return result, err
}
