package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppID   int
	AppHash string
}

func Load() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	appIDStr := os.Getenv("TELEGRAM_API_ID")
	appID, err := strconv.Atoi(appIDStr)
	if err != nil {
		log.Fatal("TELEGRAM_API_ID must be a number")
	}

	appHash := os.Getenv("TELEGRAM_API_HASH")
	if appHash == "" {
		log.Fatal("TELEGRAM_API_HASH is required")
	}

	return &Config{
		AppID:   appID,
		AppHash: appHash,
	}
}
