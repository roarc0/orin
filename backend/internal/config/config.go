package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port           string
	DatabaseURL    string
	AuthMode       string
	DevAuthSubject string
	DevAuthEmail   string
	DevAuthDisplay string
	LogLevel       string
	MetricsEnabled bool
	TracingEnabled bool
	OTLPEndpoint   string
}

func Load() (*Config, error) {
	c := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    requireEnv("DATABASE_URL"),
		AuthMode:       getEnv("AUTH_MODE", "jwt"),
		DevAuthSubject: getEnv("DEV_AUTH_SUBJECT", "dev-user-1"),
		DevAuthEmail:   getEnv("DEV_AUTH_EMAIL", "dev@example.com"),
		DevAuthDisplay: getEnv("DEV_AUTH_DISPLAY_NAME", "Dev User"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		MetricsEnabled: getEnv("METRICS_ENABLED", "true") == "true",
		TracingEnabled: getEnv("TRACING_ENABLED", "false") == "true",
		OTLPEndpoint:   getEnv("OTLP_ENDPOINT", ""),
	}
	return c, nil
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %s is not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
