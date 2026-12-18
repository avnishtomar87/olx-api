package main

import (
	"log"
	"net/http"
	"time"

	"github.com/avnishtomar87/olx-api/internal/config"
)

func main() {
	log.Printf("starting olx server")

	cnf := config.MustLoad()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`"{"status":"ok"}"`))
	})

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
