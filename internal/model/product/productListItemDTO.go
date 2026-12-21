package product

import "github.com/google/uuid"

type ProductListItemDTO struct {
	PublicID      uuid.UUID `json:"public_id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Brand         string    `json:"brand"`
	Category      string    `json:"category"`
	Gender        string    `json:"gender"`
	Price         int64     `json:"price"`
	DiscountPrice *int64    `json:"discount_price,omitempty"`
	Currency      string    `json:"currency"`
	MainImageURL  string    `json:"main_image_url"`
}
