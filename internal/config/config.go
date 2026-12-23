package config

import (
	"os"
)

type Config struct {
	DBUri   string
	AppPort string
}

func Load() (*Config, error) {
	cfg := &Config{
		DBUri:   getEnv("DB_URI", "URI MONGO"),
		AppPort: getEnv("PORT", "8080"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}
