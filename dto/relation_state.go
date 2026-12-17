package dto

import "github.com/gpt-backend/models"

type RelationStatePostDTO struct {
	ObserverID  uint    `json:"observer_id"`
	ObserveeID  uint    `json:"observee_id"`
	Frame       uint    `json:"frame"`
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}

type RelationStateGetDTO struct {
	ID          uint    `json:"id"`
	ObserverID  uint    `json:"observer_id"`
	ObserveeID  uint    `json:"observee_id"`
	Frame       uint    `json:"frame"`
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}

func (d RelationStatePostDTO) ToModel() *models.RelationState {
	return &models.RelationState{
		ObserverID:  d.ObserverID,
		ObserveeID:  d.ObserveeID,
		Frame:       d.Frame,
		Familiarity: d.Familiarity,
		Judgement:   d.Judgement,
	}
}

func NewRelationStateGetDTO(state *models.RelationState) RelationStateGetDTO {
	return RelationStateGetDTO{
		ID:          state.ID,
		ObserverID:  state.ObserverID,
		ObserveeID:  state.ObserveeID,
		Frame:       state.Frame,
		Familiarity: state.Familiarity,
		Judgement:   state.Judgement,
	}
}

func NewRelationStateGetDTOs(states []models.RelationState) []RelationStateGetDTO {
	result := make([]RelationStateGetDTO, 0, len(states))
	for i := range states {
		result = append(result, NewRelationStateGetDTO(&states[i]))
	}
	return result
}
