package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterEventMux(mux *http.ServeMux, handler *handlers.EventHandler) {
	mux.HandleFunc("POST /event", handler.CreateHandler)
	mux.HandleFunc("GET /event/{layername}", handler.GetByLayerHandler)
}
