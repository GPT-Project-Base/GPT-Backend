package dto

import "github.com/gpt-backend/models"

type LocationPostDTO struct {
	ID    uint   `json:"location_id"`
	Links []uint `json:"links"`
}

type LocationGetDTO struct {
	ID    uint   `json:"id"`
	Links []uint `json:"links"`
}

func (d LocationPostDTO) ToModel() *models.Location {
	return &models.Location{
		Model: gormModel(d.ID),
		Links: d.Links,
	}
}

func NewLocationGetDTO(location *models.Location) LocationGetDTO {
	return LocationGetDTO{
		ID:    location.ID,
		Links: location.Links,
	}
}

func NewLocationGetDTOs(locations []models.Location) []LocationGetDTO {
	result := make([]LocationGetDTO, 0, len(locations))
	for i := range locations {
		result = append(result, NewLocationGetDTO(&locations[i]))
	}
	return result
}
