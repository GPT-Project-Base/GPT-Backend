package handlers

import (
	"net/http"
	"encoding/json"
	"github.com/gpt-backend/services"
)

type CreateAgentRequest struct {
	Willingness 	uint	`json:"willingness"`
	Susceptability 	uint	`json:"susceptability"`
	Opinions 		[]uint	`json:"opinions"`
	Confidence 		[]uint	`json:"confidence"`
}

type agentHandler struct {
	agentService 		services.AgentService
}


func (h *agentHandler) createAgentHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateAgentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
	}

	h.agentService.CreateAgent(req);
}


func newAgentHandler(agentService services.AgentService) *agentHandler {
	return &agentHandler {
		agentService: agentService,
	}
}
