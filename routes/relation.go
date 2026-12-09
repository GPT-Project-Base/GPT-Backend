package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterRelationMux(mux *http.ServeMux, handler *handlers.RelationHandler) {
	mux.HandleFunc("GET /relation/{id}", handler.GetOneByIdHandler)
	mux.HandleFunc("POST /relation", handler.CreateHandler)
	mux.HandleFunc("PATCH /relation/{id}", handler.UpdateHandler)
	mux.HandleFunc("DELETE /relation/{id}", handler.DeleteOneByIdHandler)
}
