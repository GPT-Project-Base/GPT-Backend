package dto

import "github.com/gpt-backend/models"

type LocationStatePostDTO struct {
	AgentID    uint `json:"agent_id"`
	LocationID uint `json:"location_id"`
	Frame      uint `json:"frame"`
}

type LocationStateGetDTO struct {
	ID         uint `json:"id"`
	AgentID    uint `json:"agent_id"`
	LocationID uint `json:"location_id"`
	Frame      uint `json:"frame"`
}

func (d LocationStatePostDTO) ToModel() *models.LocationState {
	return &models.LocationState{
		AgentID:    d.AgentID,
		LocationID: d.LocationID,
		Frame:      d.Frame,
	}
}

func NewLocationStateGetDTO(state *models.LocationState) LocationStateGetDTO {
	return LocationStateGetDTO{
		ID:         state.ID,
		AgentID:    state.AgentID,
		LocationID: state.LocationID,
		Frame:      state.Frame,
	}
}

func NewLocationStateGetDTOs(states []models.LocationState) []LocationStateGetDTO {
	result := make([]LocationStateGetDTO, 0, len(states))
	for i := range states {
		result = append(result, NewLocationStateGetDTO(&states[i]))
	}
	return result
}
