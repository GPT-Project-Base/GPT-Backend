package dto

import "github.com/gpt-backend/models"

type AgentPostDTO struct {
	ID             uint    `json:"agent_id"`
	Name           string  `json:"name"`
	Susceptibility float64 `json:"susceptibility"`
	Willingness    float64 `json:"willingness"`
}

type AgentGetDTO struct {
	ID             uint    `json:"id"`
	Name           string  `json:"name"`
	Susceptibility float64 `json:"susceptibility"`
	Willingness    float64 `json:"willingness"`
}

func (d AgentPostDTO) ToModel() *models.Agent {
	return &models.Agent{
		Model:          gormModel(d.ID),
		Name:           d.Name,
		Susceptibility: d.Susceptibility,
		Willingness:    d.Willingness,
	}
}

func NewAgentGetDTO(agent *models.Agent) AgentGetDTO {
	return AgentGetDTO{
		ID:             agent.ID,
		Name:           agent.Name,
		Susceptibility: agent.Susceptibility,
		Willingness:    agent.Willingness,
	}
}

func NewAgentGetDTOs(agents []models.Agent) []AgentGetDTO {
	result := make([]AgentGetDTO, 0, len(agents))
	for i := range agents {
		result = append(result, NewAgentGetDTO(&agents[i]))
	}
	return result
}
