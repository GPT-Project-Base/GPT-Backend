package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterLocationMux(mux *http.ServeMux, handler *handlers.LocationHandler) {
	mux.HandleFunc("GET /location/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /location", handler.CreateHandler)
	mux.HandleFunc("PATCH /location/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /location/{id}", handler.DeleteOneByIdHandler)
}
