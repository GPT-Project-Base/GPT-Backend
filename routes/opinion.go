package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterOpinionMux(mux *http.ServeMux, handler *handlers.OpinionHandler) {
	mux.HandleFunc("GET /opinion/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /opinion", handler.CreateHandler)
	mux.HandleFunc("PATCH /opinion/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /opinion/{id}", handler.DeleteOneByIdHandler)
}
