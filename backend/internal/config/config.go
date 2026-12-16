// Package config loads and validates runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	GroqAPIKey     string
	GroqModel      string
	CacheTTL       time.Duration
	CacheMaxItems  int
	RequestTimeout time.Duration
	AllowedOrigin  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	apiKey := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))
	if apiKey == "" {
		return nil, errors.New("GROQ_API_KEY is required")
	}

	cacheTTL, err := parseDurationEnv("CACHE_TTL", 10*time.Minute)
	if err != nil {
		return nil, err
	}

	cacheMaxItems, err := parseIntEnv("CACHE_MAX_ITEMS", 500)
	if err != nil {
		return nil, err
	}

	reqTimeout, err := parseDurationEnv("REQUEST_TIMEOUT", 15*time.Second)
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:           getEnvOrDefault("PORT", "8080"),
		GroqAPIKey:     apiKey,
		GroqModel:      getEnvOrDefault("GROQ_MODEL", "openai/gpt-oss-120b"),
		CacheTTL:       cacheTTL,
		CacheMaxItems:  cacheMaxItems,
		RequestTimeout: reqTimeout,
		AllowedOrigin:  getEnvOrDefault("ALLOWED_ORIGIN", "http://localhost:5173"),
	}, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid duration for %s: %q", key, raw)
	}
	return d, nil
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid integer for %s: %q", key, raw)
	}
	return v, nil
}
