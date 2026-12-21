package router

import (
	"bff/internal/connector/restserver/endpoint/create_stock_receipt"
	"bff/internal/connector/restserver/endpoint/get_product"
	"bff/internal/connector/restserver/endpoint/get_products"
	"errors"

	"github.com/gin-gonic/gin"
)

const (
	basePath      = "/api/bff"
	productsPath  = "/products"
	inventoryPath = "/inventory"
)

type Router struct {
	getProducts *getProducts.GetProducts
	getProduct  *getProduct.GetProduct
	receiving   *receiving.CreateStockReceipt
}

func (r *Router) Register(rg gin.IRouter) {
	base := rg.Group(basePath)
	base.GET(productsPath, r.getProducts.Endpoint)
	base.GET(productsPath+"/:id", r.getProduct.Endpoint)
	base.POST("/stock-receipts", r.receiving.Endpoint)
	base.GET(inventoryPath, r.getProducts.Endpoint)
	// Admin routes
	base.GET(basePath+"/products-detailed", r.getProducts.Endpoint)
}

// New creates a Router.
func New(
	getProducts *getProducts.GetProducts,
	detail *getProduct.GetProduct,
	receipts *receiving.CreateStockReceipt,
) (*Router, error) {

	if getProducts == nil || detail == nil || receipts == nil {
		return nil, errors.New("router: missing endpoint")
	}
	return &Router{getProducts: getProducts, getProduct: detail, receiving: receipts}, nil
}

// MustNew creates a Router and panics if initialization fails.
func MustNew(
	getProducts *getProducts.GetProducts,
	detail *getProduct.GetProduct,
	receipts *receiving.CreateStockReceipt,
) *Router {

	r, err := New(
		getProducts,
		detail,
		receipts,
	)
	if err != nil {
		panic(err)
	}
	return r
}
