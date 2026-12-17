package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterAgentMux(mux *http.ServeMux, handler *handlers.AgentHandler) {
	mux.HandleFunc("POST /agent", handler.CreateHandler)
	mux.HandleFunc("GET /agent", handler.GetAllHandler)
}
