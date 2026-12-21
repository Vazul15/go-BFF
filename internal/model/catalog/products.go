// Package catalog defines product views enriched by the BFF.
package catalog

import (
	"bff/internal/model"
	"bff/internal/model/product"
)

type ProductWithAvailabilityList = model.Page[ProductWithAvailability]

type ProductWithAvailability struct {
	product.ProductListItemDTO
	Availability *int `json:"availability"`
}
