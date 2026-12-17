package main

import "log"

// @title GPT Backend API
// @version 1.0
// @description HTTP API for projects, agents, locations, opinions, states, and events.
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {
	filename := "main.db"

	srv := NewServer(&filename)
	swaggerSrv := NewSwaggerServer()

	go func() {
		log.Printf("Swagger UI available at http://localhost:8086/swagger/index.html")
		log.Fatal(swaggerSrv.ListenAndServe())
	}()

	log.Fatal(srv.ListenAndServe())
}
