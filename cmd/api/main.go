package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/avnishtomar87/olx-api/internal/config"
	"github.com/avnishtomar87/olx-api/internal/db"
	"github.com/avnishtomar87/olx-api/internal/handlers"
	"github.com/avnishtomar87/olx-api/internal/middleware"
)

func main() {

	cnf := config.MustLoad()
	loggerHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})
	logger := slog.New(loggerHandler)
	slog.SetDefault(logger)

	db, dberr := db.Connect(cnf.DatabaseUrl)
	if dberr != nil {
		log.Fatalf("main.db.connect: %v", dberr)
	}

	log.Printf("db connection success")

	log.Printf("starting olx server")

	mux := http.NewServeMux()
	lh := handlers.NewListingHandler(db, logger)
	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)
	mux.HandleFunc("POST /listings", lh.Create)
	handler := middleware.RequestId(mux)
	srv := http.Server{
		Addr:         ":" + cnf.PORT,
		Handler:      handler,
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
