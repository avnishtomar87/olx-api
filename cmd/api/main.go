package main

import (
	"log"
	"net/http"
	"time"

	"github.com/avnishtomar87/olx-api/internal/config"
	"github.com/avnishtomar87/olx-api/internal/handlers"
)

func main() {
	log.Printf("starting olx server")

	cnf := config.MustLoad()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)

	srv := http.Server{
		Addr:         ":" + cnf.PORT,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 10,
	}

	log.Printf("server is listening on port %s", srv.Addr)
	err := srv.ListenAndServe()
	if err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
