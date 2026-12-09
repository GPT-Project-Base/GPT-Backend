package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterFrameMux(mux *http.ServeMux, handler *handlers.FrameHandler) {
	mux.HandleFunc("GET /frame/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /frame", handler.CreateHandler)
	mux.HandleFunc("PATCH /frame/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /frame/{id}", handler.DeleteOneByIdHandler)
}
