package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl string
	PORT string
}

var AppConfig *Config

func getEnv(key string, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found")
	}

	AppConfig = &Config{
		DBUrl: getEnv("DATABASE_URL", "appuser:apppassword@tcp(127.0.0.1:3306)/backend_dummy?parseTime=true"),
		PORT: getEnv("PORT", "8000"),
	}
}