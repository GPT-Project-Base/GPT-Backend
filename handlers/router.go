package handlers

import (
	"net/http"
	"github.com/gpt-backend/services"
)

// THIS FUNCTION will later be separated into its own package for each major feature
func RegisterAgentRoutes (mux *http.ServeMux, agentService services.AgentService) *http.ServeMux {

	handler := newAgentHandler(agentService)
	mux.HandleFunc("POST /agent", handler.createAgentHandler)

	return mux
}
