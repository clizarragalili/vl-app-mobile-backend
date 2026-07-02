package config

import (
	"fmt"
	"strings"
	"time"
)

type EmailConfig struct {
	Enabled   bool
	Provider  string
	Host      string
	Port      int
	Username  string
	Password  string
	FromEmail string
	FromName  string
	VerifyTTL time.Duration
	PublicURL string

	MicrosoftTenantID     string
	MicrosoftClientID     string
	MicrosoftClientSecret string
}

func loadEmailConfig() (EmailConfig, error) {
	enabled, err := parseBoolEnv("EMAIL_ENABLED", false)
	if err != nil {
		return EmailConfig{}, err
	}
	if !enabled {
		enabled, err = parseBoolEnv("SMTP_ENABLED", false)
		if err != nil {
			return EmailConfig{}, err
		}
	}

	port, err := parseIntEnv("SMTP_PORT", 587)
	if err != nil {
		return EmailConfig{}, err
	}

	ttl, err := time.ParseDuration(getEnv("EMAIL_VERIFY_TTL", "24h"))
	if err != nil {
		return EmailConfig{}, fmt.Errorf("EMAIL_VERIFY_TTL inválido: %w", err)
	}

	provider := strings.ToLower(getEnv("EMAIL_PROVIDER", ""))
	if provider == "" {
		if getEnv("MICROSOFT_CLIENT_ID", "") != "" {
			provider = "microsoft"
		} else {
			provider = "smtp"
		}
	}

	return EmailConfig{
		Enabled:               enabled,
		Provider:              provider,
		Host:                  getEnv("SMTP_HOST", "smtp.office365.com"),
		Port:                  port,
		Username:              getEnv("SMTP_USER", ""),
		Password:              getEnv("SMTP_PASSWORD", ""),
		FromEmail:             getEnv("SMTP_FROM_EMAIL", "noreply@viajeslili.com"),
		FromName:              getEnv("SMTP_FROM_NAME", "Viajes Lili"),
		VerifyTTL:             ttl,
		PublicURL:             getEnv("APP_PUBLIC_URL", "http://localhost:8080"),
		MicrosoftTenantID:     getEnv("MICROSOFT_TENANT_ID", ""),
		MicrosoftClientID:     getEnv("MICROSOFT_CLIENT_ID", ""),
		MicrosoftClientSecret: getEnv("MICROSOFT_CLIENT_SECRET", ""),
	}, nil
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	raw := getEnv(key, "")
	if raw == "" {
		return fallback, nil
	}
	return parseBool(raw, key)
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := getEnv(key, "")
	if raw == "" {
		return fallback, nil
	}
	return parseInt(raw, key)
}

func parseBool(value, key string) (bool, error) {
	switch value {
	case "true", "1", "yes":
		return true, nil
	case "false", "0", "no":
		return false, nil
	default:
		return false, fmt.Errorf("%s inválido", key)
	}
}

func parseInt(value, key string) (int, error) {
	var n int
	_, err := fmt.Sscanf(value, "%d", &n)
	if err != nil {
		return 0, fmt.Errorf("%s inválido: %w", key, err)
	}
	return n, nil
}
