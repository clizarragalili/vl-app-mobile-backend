package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	goredis "github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Enabled  bool
	Host     string
	Port     int
	Username string
	Password string
	DB       int
	URL      string
}

func loadRedisConfig() (RedisConfig, error) {
	enabled, err := strconv.ParseBool(getEnv("REDIS_ENABLED", "true"))
	if err != nil {
		return RedisConfig{}, fmt.Errorf("REDIS_ENABLED inválido: %w", err)
	}

	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		cfg, err := parseRedisURL(redisURL)
		if err != nil {
			return RedisConfig{}, err
		}
		cfg.Enabled = enabled
		return cfg, nil
	}

	port, err := strconv.Atoi(getEnv("REDIS_PORT", "6379"))
	if err != nil {
		return RedisConfig{}, fmt.Errorf("REDIS_PORT inválido: %w", err)
	}

	db, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return RedisConfig{}, fmt.Errorf("REDIS_DB inválido: %w", err)
	}

	return RedisConfig{
		Enabled:  enabled,
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     port,
		Username: getEnv("REDIS_USERNAME", ""),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       db,
	}, nil
}

func parseRedisURL(raw string) (RedisConfig, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return RedisConfig{}, fmt.Errorf("REDIS_URL inválida: %w", err)
	}

	if u.Scheme != "redis" && u.Scheme != "rediss" {
		return RedisConfig{}, fmt.Errorf("REDIS_URL debe usar esquema redis o rediss")
	}

	host := u.Hostname()
	if host == "" {
		return RedisConfig{}, fmt.Errorf("REDIS_URL sin host")
	}

	port := 6379
	if portStr := u.Port(); portStr != "" {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return RedisConfig{}, fmt.Errorf("REDIS_URL puerto inválido: %w", err)
		}
	}

	password, _ := u.User.Password()
	username := u.User.Username()

	db := 0
	if path := strings.TrimPrefix(u.Path, "/"); path != "" {
		db, err = strconv.Atoi(path)
		if err != nil {
			return RedisConfig{}, fmt.Errorf("REDIS_URL db inválida: %w", err)
		}
	}

	return RedisConfig{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		DB:       db,
		URL:      raw,
	}, nil
}

func (r RedisConfig) Options() (*goredis.Options, error) {
	if r.URL != "" {
		opts, err := goredis.ParseURL(r.URL)
		if err != nil {
			return nil, fmt.Errorf("parsear REDIS_URL: %w", err)
		}
		return opts, nil
	}

	return &goredis.Options{
		Addr:     fmt.Sprintf("%s:%d", r.Host, r.Port),
		Username: r.Username,
		Password: r.Password,
		DB:       r.DB,
	}, nil
}

func (r RedisConfig) RedactedAddr() string {
	if r.URL != "" {
		u, err := url.Parse(r.URL)
		if err != nil {
			return "redis://***"
		}
		if u.User != nil {
			u.User = url.UserPassword("***", "***")
		}
		return u.String()
	}
	return fmt.Sprintf("redis://%s:***@%s:%d/%d", r.Username, r.Host, r.Port, r.DB)
}
