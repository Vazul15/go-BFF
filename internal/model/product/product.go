// Package product defines the Products addin's beauty catalog contracts.
package product

import (
	"time"

	"github.com/google/uuid"
)

type ECategory string
type EProductType string

type CatalogFields struct {
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Brand        string    `json:"brand"`
	Category     ECategory `json:"category"`
	SkinTypes    []string  `json:"skin_types"`
	Currency     string    `json:"currency"`
	MainImageURL string    `json:"main_image_url"`
}

type ProductFields struct {
	CatalogFields
	Usage            string       `json:"usage,omitempty"`
	Ingredients      string       `json:"ingredients,omitempty"`
	ShortDescription string       `json:"short_description,omitempty"`
	Description      string       `json:"description"`
	Tags             []string     `json:"tags,omitempty"`
	Gallery          []string     `json:"gallery,omitempty"`
	Type             EProductType `json:"type"`
	IsFeatured       bool         `json:"is_featured"`
}

type PackFields struct {
	Price             int64      `json:"price"`
	DiscountPrice     *int64     `json:"discount_price,omitempty"`
	DiscountExpiresAt *time.Time `json:"discount_expires_at,omitempty"`
	SKU               string     `json:"sku"`
	Amount            int32      `json:"amount"`
	Unit              string     `json:"unit"`
	Barcode           string     `json:"barcode,omitempty"`
}

type ProductPack struct {
	PackFields
	PublicID        uuid.UUID `json:"public_id"`
	Version         int64     `json:"version"`
	DiscountPercent *int32    `json:"discount_percent,omitempty"`
}

type UpdateProductPack struct {
	PackFields
	Version int64 `json:"version"`
}

type Product struct {
	ProductFields
	PublicID uuid.UUID     `json:"public_id"`
	Version  int64         `json:"version"`
	Packs    []ProductPack `json:"packs"`
}

type CreateProduct struct {
	ProductFields
	Packs []PackFields `json:"packs"`
}

type UpdateProduct struct {
	ProductFields
	Version int64 `json:"version"`
}
