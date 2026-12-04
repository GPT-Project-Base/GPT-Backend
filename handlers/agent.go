package handlers

import (
	"net/http"
	"encoding/json"
	"github.com/gpt-backend/services"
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


type agentHandler struct {
	agentService 		services.AgentService
}

func (h *agentHandler) createAgentHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateAgentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
	}

	agent, err := h.agentService.CreateAgent(r.Context(), TranslateCreateRequestToModel(&req));
	if err != nil {

	}

	res := TranslateModelToResponse(&agent)

	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, "Internal Server Error", http.StatusBadRequest)
	}
}

func newAgentHandler(agentService services.AgentService) *agentHandler {
	return &agentHandler {
		agentService: agentService,
	}
}
