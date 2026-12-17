package dto

import "github.com/gpt-backend/models"

type LocationCreate struct {
	Links []uint `json:"links"`
}

// LocationUpdate uses a pointer to distinguish an omitted field from an explicit empty slice.
type LocationUpdate struct {
	Links *[]uint `json:"links"`
}

type LocationResponse struct {
	ID    uint   `json:"id"`
	Links []uint `json:"links"`
}

func (s LocationCreate) ToModel() *models.Location {
	return &models.Location{
		Links: s.Links,
	}
}

func (s LocationUpdate) ApplyToModel(location *models.Location) {
	if s.Links != nil {
		location.Links = *s.Links
	}
}

func NewLocationResponse(location *models.Location) *LocationResponse {
	return &LocationResponse{
		ID:    location.ID,
		Links: location.Links,
	}
}
