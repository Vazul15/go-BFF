package router

import (
	"errors"

	"bff/internal/connector/restserver/endpoint/delete_product"
	"bff/internal/connector/restserver/endpoint/delete_product_pack"
	"bff/internal/connector/restserver/endpoint/get_product"
	"bff/internal/connector/restserver/endpoint/get_product_pack_availability"
	"bff/internal/connector/restserver/endpoint/get_products"
	"bff/internal/connector/restserver/endpoint/get_products_with_availability"
	"bff/internal/connector/restserver/endpoint/post_product"
	"bff/internal/connector/restserver/endpoint/post_product_pack"
	"bff/internal/connector/restserver/endpoint/post_stock_receipt"
	"bff/internal/connector/restserver/endpoint/put_product"
	"bff/internal/connector/restserver/endpoint/put_product_pack"

	"github.com/gin-gonic/gin"
)

const (
	basePath         = "/api/bff"
	productsPath     = "/products"
	availabilityPath = "/availability"
)

type Router struct {
	getProduct                 *get_product.GetProduct
	getProducts                *get_products.GetProducts
	getProductPackAvailability *get_product_pack_availability.GetProductPackAvailability
	productsWithAvailability   *get_products_with_availability.GetProductsWithAvailability
	postProduct                *post_product.PostProduct
	postProductPack            *post_product_pack.PostProductPack
	postStockReceipt           *post_stock_receipt.PostStockReceipt
	putProduct                 *put_product.PutProduct
	putProductPack             *put_product_pack.PutProductPack
	deleteProduct              *delete_product.DeleteProduct
	deleteProductPack          *delete_product_pack.DeleteProductPack
}

func (r *Router) Register(rg gin.IRouter) {
	base := rg.Group(basePath)
	base.GET(productsPath+"/:public_id", r.getProduct.Endpoint)
	base.GET(productsPath, r.getProducts.Endpoint)
	base.POST(productsPath, r.postProduct.Endpoint)
	base.POST(productsPath+"/:public_id/packs", r.postProductPack.Endpoint)
	base.POST("/stock-receipts", r.postStockReceipt.Endpoint)
	base.PUT(productsPath+"/packs/:public_id", r.putProductPack.Endpoint)
	base.PUT(productsPath+"/:public_id", r.putProduct.Endpoint)
	base.DELETE(productsPath+"/packs/:public_id", r.deleteProductPack.Endpoint)
	base.DELETE(productsPath+"/:public_id", r.deleteProduct.Endpoint)
	// Admin routes
	base.GET("/products-detailed", r.productsWithAvailability.Endpoint)
	base.GET(availabilityPath+"/packs/:public_id", r.getProductPackAvailability.Endpoint)
}

// New creates a Router.
func New(
	getProduct *get_product.GetProduct,
	getProducts *get_products.GetProducts,
	getProductsWithAvailability *get_products_with_availability.GetProductsWithAvailability,
	getProductPackAvailability *get_product_pack_availability.GetProductPackAvailability,
	createProduct *post_product.PostProduct,
	createProductPack *post_product_pack.PostProductPack,
	createStockReceipt *post_stock_receipt.PostStockReceipt,
	updateProduct *put_product.PutProduct,
	updatePack *put_product_pack.PutProductPack,
	deleteProduct *delete_product.DeleteProduct,
	deletePack *delete_product_pack.DeleteProductPack,
) (*Router, error) {

	if getProduct == nil || getProducts == nil || getProductsWithAvailability == nil || getProductPackAvailability == nil || createProduct == nil || createProductPack == nil || createStockReceipt == nil || updateProduct == nil || deleteProduct == nil || updatePack == nil || deletePack == nil {
		return nil, errors.New("router: missing endpoint")
	}
	return &Router{
		getProduct:                 getProduct,
		getProducts:                getProducts,
		productsWithAvailability:   getProductsWithAvailability,
		getProductPackAvailability: getProductPackAvailability,
		postProduct:                createProduct,
		postProductPack:            createProductPack,
		postStockReceipt:           createStockReceipt,
		putProduct:                 updateProduct,
		putProductPack:             updatePack,
		deleteProduct:              deleteProduct,
		deleteProductPack:          deletePack,
	}, nil
}

// MustNew creates a Router and panics if initialization fails.
func MustNew(
	getProduct *get_product.GetProduct,
	getProducts *get_products.GetProducts,
	getProductsWithAvailability *get_products_with_availability.GetProductsWithAvailability,
	getProductPackAvailability *get_product_pack_availability.GetProductPackAvailability,
	createProduct *post_product.PostProduct,
	createProductPack *post_product_pack.PostProductPack,
	createStockReceipt *post_stock_receipt.PostStockReceipt,
	updateProduct *put_product.PutProduct,
	updatePack *put_product_pack.PutProductPack,
	deleteProduct *delete_product.DeleteProduct,
	deletePack *delete_product_pack.DeleteProductPack,
) *Router {

	r, err := New(
		getProduct,
		getProducts,
		getProductsWithAvailability,
		getProductPackAvailability,
		createProduct,
		createProductPack,
		createStockReceipt,
		updateProduct,
		updatePack,
		deleteProduct,
		deletePack,
	)
	if err != nil {
		panic(err)
	}
	return r
}
