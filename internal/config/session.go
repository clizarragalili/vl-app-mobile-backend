package config

import (
	"fmt"
	"time"
)

type SessionConfig struct {
	IdleTimeout time.Duration
	MaxTTL      time.Duration
	AdminAPIKey string
}

func loadSessionConfig() (SessionConfig, error) {
	idle, err := time.ParseDuration(getEnv("SESSION_IDLE_TIMEOUT", "30m"))
	if err != nil {
		return SessionConfig{}, fmt.Errorf("SESSION_IDLE_TIMEOUT inválido: %w", err)
	}

	maxTTL, err := time.ParseDuration(getEnv("SESSION_MAX_TTL", "24h"))
	if err != nil {
		return SessionConfig{}, fmt.Errorf("SESSION_MAX_TTL inválido: %w", err)
	}

	return SessionConfig{
		IdleTimeout: idle,
		MaxTTL:      maxTTL,
		AdminAPIKey: getEnv("ADMIN_API_KEY", "change-me-in-production"),
	}, nil
}
