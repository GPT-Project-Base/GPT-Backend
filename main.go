package main

import "log"

func main() {
	filename := "main.db"

	srv := NewServer(&filename)

	log.Fatal(srv.ListenAndServe())
}
