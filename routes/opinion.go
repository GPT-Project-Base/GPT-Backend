package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterOpinionMux(mux *http.ServeMux, handler *handlers.OpinionHandler) {
	mux.HandleFunc("POST /opinion", handler.CreateHandler)
	mux.HandleFunc("GET /opinion", handler.GetAllHandler)
}
