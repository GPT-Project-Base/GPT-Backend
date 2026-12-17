package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterLocationMux(mux *http.ServeMux, handler *handlers.LocationHandler) {
	mux.HandleFunc("POST /location", handler.CreateHandler)
	mux.HandleFunc("GET /location", handler.GetAllHandler)
}
