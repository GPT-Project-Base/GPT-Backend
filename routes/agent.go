package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterAgentMux(mux *http.ServeMux, handler *handlers.AgentHandler) {
	mux.HandleFunc("GET /agent/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /agent", handler.CreateHandler)
	mux.HandleFunc("PATCH /agent/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /agent/{id}", handler.DeleteOneByIdHandler)
}
