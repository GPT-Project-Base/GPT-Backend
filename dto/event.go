package dto

import "github.com/gpt-backend/models"

type EventPostDTO struct {
	Layer  string `json:"layer"`
	Status string `json:"status"`
}

type EventGetDTO struct {
	ID     uint   `json:"id"`
	Layer  string `json:"layer"`
	Status string `json:"status"`
}

func (d EventPostDTO) ToModel() *models.Event {
	return &models.Event{
		Layer:  d.Layer,
		Status: d.Status,
	}
}

func NewEventGetDTO(event *models.Event) EventGetDTO {
	return EventGetDTO{
		ID:     event.ID,
		Layer:  event.Layer,
		Status: event.Status,
	}
}
