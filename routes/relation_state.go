package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterRelationStateMux(mux *http.ServeMux, handler *handlers.RelationStateHandler) {
	mux.HandleFunc("POST /relation", handler.CreateHandler)
	mux.HandleFunc("GET /relation", handler.GetAllHandler)
}
