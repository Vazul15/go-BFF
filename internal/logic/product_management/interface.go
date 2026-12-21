package product_management

import (
	"bff/internal/model/product"

	"github.com/gin-gonic/gin"
)

type IProductOrchestrator interface {
	CreateProduct(ctx *gin.Context, productReq product.Product) (product.Product, error)
	UpdateProduct(ctx *gin.Context, productReq product.Product) (product.Product, error)
}
