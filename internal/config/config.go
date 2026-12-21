package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT        string
	ENV         string
	DatabaseUrl string
}

func MustLoad() Config {

	enverr := godotenv.Load()
	if enverr != nil {
		panic("failed to load env file")
	}

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT not found")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV not found")
	}

	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		panic("database url not found")
	}
	return Config{
		PORT:        port,
		ENV:         env,
		DatabaseUrl: databaseUrl,
	}
}
