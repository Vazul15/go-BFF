package router

import (
	"errors"

	"bff/internal/connector/restserver/endpoint/delete_product"
	getProduct "bff/internal/connector/restserver/endpoint/get_product"
	getProducts "bff/internal/connector/restserver/endpoint/get_products"
	withAvailability "bff/internal/connector/restserver/endpoint/get_products_with_availability"
	"bff/internal/connector/restserver/endpoint/post_product"
	"bff/internal/connector/restserver/endpoint/post_product_pack"
	"bff/internal/connector/restserver/endpoint/post_stock_receipt"
	"bff/internal/connector/restserver/endpoint/put_product"

	"github.com/gin-gonic/gin"
)

const (
	basePath     = "/api/bff"
	productsPath = "/products"
)

type Router struct {
	getProduct               *getProduct.GetProduct
	getProducts                 *getProducts.GetProducts
	productsWithAvailability *withAvailability.GetProductsWithAvailability
	postProduct              *post_product.PostProduct
	postProductPack          *post_product_pack.PostProductPack
	postStockReceipt         *post_stock_receipt.PostStockReceipt
	putProduct               *put_product.PutProduct
	deleteProduct            *delete_product.DeleteProduct
}

func (r *Router) Register(rg gin.IRouter) {
	base := rg.Group(basePath)
	base.GET(productsPath+"/:public_id", r.getProduct.Endpoint)
	base.GET(productsPath, r.getProducts.Endpoint)
	base.POST(productsPath, r.postProduct.Endpoint)
	base.POST(productsPath+"/:public_id/packs", r.postProductPack.Endpoint)
	base.POST("/stock-receipts", r.postStockReceipt.Endpoint)
	base.PUT(productsPath+"/:public_id", r.putProduct.Endpoint)
	base.DELETE(productsPath+"/:public_id", r.deleteProduct.Endpoint)
	// Admin routes
	base.GET("/products-detailed", r.productsWithAvailability.Endpoint)
}

// New creates a Router.
func New(
	getProduct *getProduct.GetProduct,
	getProducts *getProducts.GetProducts,
	productsWithAvailability *withAvailability.GetProductsWithAvailability,
	createProduct *post_product.PostProduct,
	createProductPack *post_product_pack.PostProductPack,
	createStockReceipt *post_stock_receipt.PostStockReceipt,
	updateProduct *put_product.PutProduct,
	deleteProduct *delete_product.DeleteProduct,
) (*Router, error) {

	if getProduct == nil || getProducts == nil || productsWithAvailability == nil || createProduct == nil || createProductPack == nil || createStockReceipt == nil || updateProduct == nil || deleteProduct == nil {
		return nil, errors.New("router: missing endpoint")
	}
	return &Router{
		getProduct:               getProduct,
		getProducts:                 getProducts,
		productsWithAvailability: productsWithAvailability,
		postProduct:              createProduct,
		postProductPack:          createProductPack,
		postStockReceipt:         createStockReceipt,
		putProduct:               updateProduct,
		deleteProduct:            deleteProduct,
	}, nil
}

// MustNew creates a Router and panics if initialization fails.
func MustNew(
	getProduct *getProduct.GetProduct,
	getProducts *getProducts.GetProducts,
	productsWithAvailability *withAvailability.GetProductsWithAvailability,
	createProduct *post_product.PostProduct,
	createProductPack *post_product_pack.PostProductPack,
	createStockReceipt *post_stock_receipt.PostStockReceipt,
	updateProduct *put_product.PutProduct,
	deleteProduct *delete_product.DeleteProduct,
) *Router {

	r, err := New(
		getProduct,
		getProducts,
		productsWithAvailability,
		createProduct,
		createProductPack,
		createStockReceipt,
		updateProduct,
		deleteProduct,
	)
	if err != nil {
		panic(err)
	}
	return r
}
