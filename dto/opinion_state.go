package dto

import "github.com/gpt-backend/models"

type OpinionStatePostDTO struct {
	AgentID    uint    `json:"agent_id"`
	OpinionID  uint    `json:"opinion_id"`
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
	Frame      uint    `json:"frame"`
}

type OpinionStateGetDTO struct {
	ID         uint    `json:"id"`
	AgentID    uint    `json:"agent_id"`
	OpinionID  uint    `json:"opinion_id"`
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
	Frame      uint    `json:"frame"`
}

func (d OpinionStatePostDTO) ToModel() *models.OpinionState {
	return &models.OpinionState{
		AgentID:    d.AgentID,
		OpinionID:  d.OpinionID,
		Value:      d.Value,
		Confidence: d.Confidence,
		Frame:      d.Frame,
	}
}

func NewOpinionStateGetDTO(state *models.OpinionState) OpinionStateGetDTO {
	return OpinionStateGetDTO{
		ID:         state.ID,
		AgentID:    state.AgentID,
		OpinionID:  state.OpinionID,
		Value:      state.Value,
		Confidence: state.Confidence,
		Frame:      state.Frame,
	}
}

func NewOpinionStateGetDTOs(states []models.OpinionState) []OpinionStateGetDTO {
	result := make([]OpinionStateGetDTO, 0, len(states))
	for i := range states {
		result = append(result, NewOpinionStateGetDTO(&states[i]))
	}
	return result
}
