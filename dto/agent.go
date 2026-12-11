package dto

import "github.com/gpt-backend/models"

type AgentCreate struct {
	Name           string `json:"name"`
	StartPos       uint   `json:"startPos"`
	Willingness    uint   `json:"willingness"`
	Susceptibility uint   `json:"susceptibility"`
	Opinions       []uint `json:"opinions"`
	Confidence     []uint `json:"confidence"`
}

// AgentUpdate uses pointers to distinguish omitted fields from explicit zero values.
type AgentUpdate struct {
	Name           *string `json:"name"`
	StartPos       *uint   `json:"startPos"`
	Willingness    *uint   `json:"willingness"`
	Susceptibility *uint   `json:"susceptibility"`
	Opinions       *[]uint `json:"opinions"`
	Confidence     *[]uint `json:"confidence"`
}

type AgentResponse struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	StartPos       uint   `json:"startPos"`
	Willingness    uint   `json:"willingness"`
	Susceptibility uint   `json:"susceptibility"`
	Opinions       []uint `json:"opinions"`
	Confidence     []uint `json:"confidence"`
}

func (a AgentCreate) ToModel() *models.Agent {
	return &models.Agent{
		Name:           a.Name,
		StartPos:       a.StartPos,
		Willingness:    a.Willingness,
		Susceptibility: a.Susceptibility,
		Opinions:       a.Opinions,
		Confidence:     a.Confidence,
	}
}

func (a AgentUpdate) ApplyToModel(agent *models.Agent) {
	if a.Name != nil {
		agent.Name = *a.Name
	}
	if a.StartPos != nil {
		agent.StartPos = *a.StartPos
	}
	if a.Willingness != nil {
		agent.Willingness = *a.Willingness
	}
	if a.Susceptibility != nil {
		agent.Susceptibility = *a.Susceptibility
	}
	if a.Opinions != nil {
		agent.Opinions = *a.Opinions
	}
	if a.Confidence != nil {
		agent.Confidence = *a.Confidence
	}
}

func NewAgentResponse(agent *models.Agent) *AgentResponse {
	return &AgentResponse{
		ID:             agent.ID,
		Name:           agent.Name,
		StartPos:       agent.StartPos,
		Willingness:    agent.Willingness,
		Susceptibility: agent.Susceptibility,
		Opinions:       agent.Opinions,
		Confidence:     agent.Confidence,
	}
}
