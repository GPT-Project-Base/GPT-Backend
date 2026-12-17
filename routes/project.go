package routes

import (
	"net/http"

	"github.com/gpt-backend/handlers"
)

func RegisterProjectMux(mux *http.ServeMux, handler *handlers.ProjectHandler) {
	mux.HandleFunc("GET /project", handler.GetProjectHandler)
	mux.HandleFunc("POST /project", handler.CreateProjectHandler)
	mux.HandleFunc("GET /project/state", handler.GetProjectStateHandler)
	mux.HandleFunc("POST /project/state", handler.CreateProjectStateHandler)
}
