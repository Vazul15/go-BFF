package inventory

import "github.com/google/uuid"

type AvailabilityResponse struct {
	ProductPublicID uuid.UUID `json:"productPublicID"`
	Availability    *int      `json:"availability"`
}

type PackAvailabilityResponse struct {
	PackPublicID uuid.UUID `json:"packPublicID"`
	Availability *int      `json:"availability"`
}
