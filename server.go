package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gpt-backend/database"
	_ "github.com/gpt-backend/docs"
	"github.com/gpt-backend/handlers"
	"github.com/gpt-backend/repositories"
	"github.com/gpt-backend/routes"
	"github.com/gpt-backend/services"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewMux(dbfile *string) *http.ServeMux {
	mux := http.NewServeMux()

	db, err := database.NewDatabase(dbfile)
	if err != nil {
		panic(err)
	}

	projectRepo := repositories.NewProjectRepo(db)
	agentRepo := repositories.NewAgentRepo(db)
	locationRepo := repositories.NewLocationRepo(db)
	opinionRepo := repositories.NewOpinionRepo(db)
	locationStateRepo := repositories.NewLocationStateRepo(db)
	opinionStateRepo := repositories.NewOpinionStateRepo(db)
	relationStateRepo := repositories.NewRelationStateRepo(db)
	eventRepo := repositories.NewEventRepo(db)

	projectService := services.NewProjectService(projectRepo, opinionRepo, locationRepo, agentRepo, relationStateRepo, opinionStateRepo, locationStateRepo)
	routes.RegisterProjectMux(mux, handlers.NewProjectHandler(projectService))

	routes.RegisterAgentMux(mux, handlers.NewAgentHandler(services.NewAgentService(agentRepo)))
	routes.RegisterLocationMux(mux, handlers.NewLocationHandler(services.NewLocationService(locationRepo)))
	routes.RegisterLocationStateMux(mux, handlers.NewLocationStateHandler(services.NewLocationStateService(locationStateRepo)))
	routes.RegisterOpinionMux(mux, handlers.NewOpinionHandler(services.NewOpinionService(opinionRepo)))
	routes.RegisterOpinionStateMux(mux, handlers.NewOpinionStateHandler(services.NewOpinionStateService(opinionStateRepo)))
	routes.RegisterRelationStateMux(mux, handlers.NewRelationStateHandler(services.NewRelationStateService(relationStateRepo)))
	eventService := services.NewEventService(eventRepo)
	if err := eventService.SeedStartupEvents(context.Background()); err != nil {
		panic(err)
	}
	routes.RegisterEventMux(mux, handlers.NewEventHandler(eventService))

	return mux
}

func NewServer(dbfile *string) *http.Server {
	return newServer(":8080", withCORS(NewMux(dbfile)))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func NewSwaggerServer() *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/swagger/", httpSwagger.Handler(httpSwagger.URL("doc.json")))

	return newServer(":8086", mux)
}

func newServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 200 * time.Millisecond,
		ReadTimeout:       1 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
}
