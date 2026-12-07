package handlers

import (
	"net/http"
	"github.com/gpt-backend/services"
)

type AgentHandler struct {
	service 		services.AgentService
}

func (h *AgentHandler) createAgentHandler(w http.ResponseWriter, r *http.Request) {

}

func NewAgentHandler(agentService services.AgentService) *AgentHandler {
	return &AgentHandler {
		service: agentService,
	}
}
