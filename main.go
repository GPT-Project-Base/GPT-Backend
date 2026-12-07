package main

import (
	"log"
	"github.com/gpt-backend/routes"
)

func main() {
	filename := "main.db"

	srv := NewServer(&filename)

	log.Fatal(srv.ListenAndServe())
}
