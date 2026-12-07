package main

import (
	"net/http"
	"time"
	"github.com/gpt-backend/repositories"
	"github.com/gpt-backend/database"
	"github.com/gpt-backend/services"
	"github.com/gpt-backend/handlers"
)

func NewMux(dbfile *string) *http.ServeMux{
	mux := http.NewServeMux()

	db, err := database.NewDatabase(dbfile)
	if err != nil {

	}

	// Agent Registration
	agentRepo 		:= repositories.NewAgentRepo(db)
	agentService 	:= services.NewAgentService(*agentRepo)
	handlers.RegisterAgentRoutes(mux, *agentService)

	// Space Registration
	spaceRepo 		:= repositories.NewSpaceRepo(db)
	spaceService 	:= services.NewSpaceService(*spaceRepo)
	handlers.RegisterS


	return mux
}

func NewServer(dbfile *string) *http.Server {
	mux := NewMux(dbfile)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 200 * time.Millisecond,
		ReadTimeout:       1 * time.Second,
		WriteTimeout:      1 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	return srv
}

