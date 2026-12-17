package dto

import "github.com/gpt-backend/models"

type OpinionCreate struct {
	Topic string `json:"topic"`
}

// OpinionUpdate uses a pointer to distinguish an omitted field from an explicit empty string.
type OpinionUpdate struct {
	Topic *string `json:"topic"`
}

type OpinionResponse struct {
	ID    uint   `json:"id"`
	Topic string `json:"topic"`
}

func (o OpinionCreate) ToModel() *models.Opinion {
	return &models.Opinion{
		Topic: o.Topic,
	}
}

func (o OpinionUpdate) ApplyToModel(opinion *models.Opinion) {
	if o.Topic != nil {
		opinion.Topic = *o.Topic
	}
}

func NewOpinionResponse(opinion *models.Opinion) *OpinionResponse {
	return &OpinionResponse{
		ID:    opinion.ID,
		Topic: opinion.Topic,
	}
}
