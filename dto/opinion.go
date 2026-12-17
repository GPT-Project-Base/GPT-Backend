package dto

import "github.com/gpt-backend/models"

type OpinionPostDTO struct {
	ID    uint   `json:"opinion_id"`
	Topic string `json:"topic"`
}

type OpinionGetDTO struct {
	ID    uint   `json:"id"`
	Topic string `json:"topic"`
}

func (d OpinionPostDTO) ToModel() *models.Opinion {
	return &models.Opinion{
		Model: gormModel(d.ID),
		Topic: d.Topic,
	}
}

func NewOpinionGetDTO(opinion *models.Opinion) OpinionGetDTO {
	return OpinionGetDTO{
		ID:    opinion.ID,
		Topic: opinion.Topic,
	}
}

func NewOpinionGetDTOs(opinions []models.Opinion) []OpinionGetDTO {
	result := make([]OpinionGetDTO, 0, len(opinions))
	for i := range opinions {
		result = append(result, NewOpinionGetDTO(&opinions[i]))
	}
	return result
}
