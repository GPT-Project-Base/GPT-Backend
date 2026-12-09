package dto

import "github.com/gpt-backend/models"

type SpaceCreate struct {
	Links []uint `json:"links"`
}

// SpaceUpdate uses a pointer to distinguish an omitted field from an explicit empty slice.
type SpaceUpdate struct {
	Links *[]uint `json:"links"`
}

type SpaceResponse struct {
	ID    uint   `json:"id"`
	Links []uint `json:"links"`
}

func (s SpaceCreate) ToModel() *models.Space {
	return &models.Space{
		Links: s.Links,
	}
}

func (s SpaceUpdate) ApplyToModel(space *models.Space) {
	if s.Links != nil {
		space.Links = *s.Links
	}
}

func NewSpaceResponse(space *models.Space) *SpaceResponse {
	return &SpaceResponse{
		ID:    space.ID,
		Links: space.Links,
	}
}
