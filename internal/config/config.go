// Package config loads server configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"time"
)

// Config contains all runtime configuration.
type Config struct {
	ListenAddr    string
	PublicURL     string
	DatabaseURL   string
	OperatorToken string
	LogLevel      slog.Level
	ReadTimeout   time.Duration
}

// Load reads and validates configuration from the environment.
func Load() (Config, error) {
	level := slog.LevelInfo
	if err := level.UnmarshalText([]byte(env("TESAPI_LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("parse TESAPI_LOG_LEVEL: %w", err)
	}

	publicURL := strings.TrimRight(env("TESAPI_PUBLIC_URL", "http://localhost:8080"), "/")
	parsed, err := url.Parse(publicURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Hostname() != "localhost" && parsed.Hostname() != "127.0.0.1") {
		return Config{}, fmt.Errorf("TESAPI_PUBLIC_URL must be HTTPS or localhost")
	}

	databaseURL := os.Getenv("TESAPI_DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("TESAPI_DATABASE_URL is required")
	}
	operatorToken := os.Getenv("TESAPI_OPERATOR_TOKEN")
	if operatorToken != "" && len(operatorToken) < 32 {
		return Config{}, fmt.Errorf("TESAPI_OPERATOR_TOKEN must contain at least 32 characters")
	}

	return Config{
		ListenAddr:    env("TESAPI_LISTEN_ADDR", ":8080"),
		PublicURL:     publicURL,
		DatabaseURL:   databaseURL,
		OperatorToken: operatorToken,
		LogLevel:      level,
		ReadTimeout:   15 * time.Second,
	}, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
