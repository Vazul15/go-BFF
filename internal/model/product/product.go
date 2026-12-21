// Package product defines the product data shared by the BFF and its Products adapter.
package product

import (
	"time"

	"bff/internal/model"

	"github.com/google/uuid"
)

type ProductWithVariants = model.Page[Product]

type Product struct {
	PublicID          uuid.UUID        `json:"public_id"`
	Name              string           `json:"name"`
	Slug              string           `json:"slug"`
	Brand             string           `json:"brand"`
	Category          string           `json:"category"`
	Gender            string           `json:"gender"`
	Price             int64            `json:"price"`
	DiscountPrice     *int64           `json:"discount_price,omitempty"`
	Currency          string           `json:"currency"`
	MainImageURL      string           `json:"main_image_url"`
	Material          string           `json:"material,omitempty"`
	ShortDescription  string           `json:"short_description,omitempty"`
	Description       string           `json:"description"`
	Tags              []string         `json:"tags,omitempty"`
	DiscountExpiresAt *time.Time       `json:"discount_expires_at,omitempty"`
	Gallery           []string         `json:"gallery,omitempty"`
	Type              string           `json:"type"`
	IsFeatured        bool             `json:"is_featured"`
	DiscountPercent   *int32           `json:"discount_percent,omitempty"`
	IsActive          bool             `json:"is_active,omitempty"`
	Variants          []ProductVariant `json:"variants"`
}

type ProductVariant struct {
	PublicID  uuid.UUID `json:"public_id"`
	SKU       string    `json:"sku"`
	Size      string    `json:"size"`
	Color     string    `json:"color"`
	ColorCode string    `json:"color_code,omitempty"`
	Price     *int64    `json:"price,omitempty"`
	Barcode   string    `json:"barcode,omitempty"`
}
