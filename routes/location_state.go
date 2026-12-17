package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterLocationStateMux(mux *http.ServeMux, handler *handlers.LocationStateHandler) {
	mux.HandleFunc("POST /location/state", handler.CreateHandler)
	mux.HandleFunc("GET /location/state", handler.GetAllHandler)
}
