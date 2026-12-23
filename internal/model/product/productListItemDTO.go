package product

import "github.com/google/uuid"

type ProductListItemDTO struct {
	CatalogFields
	PublicID  uuid.UUID `json:"public_id"`
	FromPrice int64     `json:"from_price,omitempty"`
}
