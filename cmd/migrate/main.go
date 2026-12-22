package main

import (
	"fmt"
	"log"
	"os"

	"github.com/avnishtomar87/olx-api/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: migrate <up | down>")
	}

	cnf := config.MustLoad()

	m, err := migrate.New(
		"file://migrations",
		cnf.DatabaseUrl)

	if err != nil {
		log.Fatalf("migration.new: %v", err)
	}

	switch os.Args[1] {
	case "migrate-up":
		log.Printf("migrate up")
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}
	case "migrate-down":
		log.Printf("migrate down")
		if err := m.Steps(-1); err != nil {
			log.Fatal(err)
		}
	default:
		log.Printf("unknown command: %s", os.Args[1])
	}

	fmt.Println("migration finished success")

}
