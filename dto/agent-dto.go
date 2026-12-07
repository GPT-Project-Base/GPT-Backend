package dto

import (
	"github.com/gpt-backend/models"
)


type CreateAgentRequest struct {
	Willingness 	uint	`json:"willingness"`
	Susceptibility 	uint	`json:"susceptability"`
	Opinions 		[]uint	`json:"opinions"`
	Confidence 		[]uint	`json:"confidence"`
}

type CreateAgentResponse struct {
	ID				uint	`json:"id"`
	Willingness 	uint	`json:"willingness"`
	Susceptibility 	uint	`json:"susceptability"`
	Opinions 		[]uint	`json:"opinions"`
	Confidence 		[]uint	`json:"confidence"`
}

func TranslateCreateRequestToModel(req *CreateAgentRequest) *models.Agent {
	return &models.Agent {
		Willingness: 	req.Willingness,
		Susceptibility: req.Susceptibility,
		Opinions:		req.Opinions,
		Confidence: 	req.Confidence,
	}

}

func TranslateModelToResponse(agent *models.Agent) *CreateAgentResponse {
	return &CreateAgentResponse {
		ID:				agent.ID,
		Willingness: 	agent.Willingness,
		Susceptibility: agent.Susceptibility,
		Opinions:		agent.Opinions,
		Confidence: 	agent.Confidence,
	}
}
