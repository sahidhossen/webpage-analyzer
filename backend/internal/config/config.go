package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DBPath               string
	FetchTimeoutSeconds  int
	LinkCheckConcurrency int
}

// Load loads config from environment file
func Load() *Config {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, loading from environemtn variables")
	}

	return &Config{
		Port:                 getEnv("PORT", "8082"),
		DBPath:               getEnv("DB_PATH", "./data/webpage_analyzer.db"),
		FetchTimeoutSeconds:  30,
		LinkCheckConcurrency: 10,
	}
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
