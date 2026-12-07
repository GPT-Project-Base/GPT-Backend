package handlers

import (
	"net/http"
	"encoding/json"
	"github.com/gpt-backend/services"
)

type AgentHandler struct {
	service 		services.AgentService
}

func (h *AgentHandler) createAgentHandler(w http.ResponseWriter, r *http.Request) {

		h.service.CreateAgentService()
}

func newAgentHandler(agentService services.AgentService) *AgentHandler {
	return &AgentHandler {
		service: agentService,
	}
}
