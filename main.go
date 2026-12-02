package main

import (
	"log"
	"github.com/gpt-backend/handlers"
)

func main() {
	filename := "main.db"

	srv := handlers.NewServer(&filename)

	log.Fatal(srv.ListenAndServe())
}
