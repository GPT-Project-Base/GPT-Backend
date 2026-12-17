package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterOpinionStateMux(mux *http.ServeMux, handler *handlers.OpinionStateHandler) {
	mux.HandleFunc("POST /opinion/state", handler.CreateHandler)
	mux.HandleFunc("GET /opinion/state", handler.GetAllHandler)
}
