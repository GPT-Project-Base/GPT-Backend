package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterSpaceMux(mux *http.ServeMux, handler *handlers.SpaceHandler) {
	mux.HandleFunc("GET /space/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /space", handler.CreateHandler)
	mux.HandleFunc("PATCH /space/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /space/{id}", handler.DeleteOneByIdHandler)
}
