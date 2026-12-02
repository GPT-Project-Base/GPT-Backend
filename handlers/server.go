package handlers

import (
	"net/http"
	"time"
	"github.com/gpt-backend/repositories"
)

func NewMux(dbfile *string) *http.ServeMux{
	db := 


	mux := http.NewServeMux()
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

