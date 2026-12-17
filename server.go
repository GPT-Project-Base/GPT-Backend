package main

import (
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

	agentRepo := repositories.NewAgentRepo(db)
	agentService := services.NewAgentService(*agentRepo)
	agentHandler := handlers.NewAgentHandler(*agentService)
	routes.RegisterAgentMux(mux, agentHandler)

	frameRepo := repositories.NewFrameRepo(db)
	frameService := services.NewFrameService(*frameRepo)
	frameHandler := handlers.NewFrameHandler(*frameService)
	routes.RegisterFrameMux(mux, frameHandler)

	opinionRepo := repositories.NewOpinionRepo(db)
	opinionService := services.NewOpinionService(*opinionRepo)
	opinionHandler := handlers.NewOpinionHandler(*opinionService)
	routes.RegisterOpinionMux(mux, opinionHandler)

	relationRepo := repositories.NewRelationRepo(db)
	relationService := services.NewRelationService(*relationRepo)
	relationHandler := handlers.NewRelationHandler(*relationService)
	routes.RegisterRelationMux(mux, relationHandler)

	spaceRepo := repositories.NewSpaceRepo(db)
	spaceService := services.NewSpaceService(*spaceRepo)
	spaceHandler := handlers.NewSpaceHandler(*spaceService)
	routes.RegisterSpaceMux(mux, spaceHandler)

	return mux
}

func NewServer(dbfile *string) *http.Server {
	return newServer(":8080", NewMux(dbfile))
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
