package config

import (
	"crypto/sha256"
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	DBDSN     string
	AuthToken [32]byte
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	token := os.Getenv("AUTH_TOKEN")
	if token == "" {
		return nil, errors.New("AUTH_TOKEN is not set")
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		DBDSN:     getEnv("DB_DSN", ""),
		AuthToken: sha256.Sum256([]byte(token)),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
