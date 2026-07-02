package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config centraliza la configuración de la aplicación (equivalente a ConfigModule en NestJS).
type Config struct {
	AppName  string
	AppEnv   string
	AppPort  int
	Database DatabaseConfig
	Redis    RedisConfig
	Session  SessionConfig
	Email    EmailConfig
	Storage  StorageConfig
	Metrics  MetricsConfig
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type MetricsConfig struct {
	Enabled bool
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, err := loadPort()
	if err != nil {
		return nil, err
	}

	metricsEnabled, err := strconv.ParseBool(getEnv("PROMETHEUS_ENABLED", "true"))
	if err != nil {
		return nil, fmt.Errorf("PROMETHEUS_ENABLED inválido: %w", err)
	}

	dbConfig, err := loadDatabaseConfig()
	if err != nil {
		return nil, err
	}

	redisConfig, err := loadRedisConfig()
	if err != nil {
		return nil, err
	}

	sessionConfig, err := loadSessionConfig()
	if err != nil {
		return nil, err
	}

	emailConfig, err := loadEmailConfig()
	if err != nil {
		return nil, err
	}

	storageConfig, err := loadStorageConfig()
	if err != nil {
		return nil, err
	}

	appEnv := getEnv("APP_ENV", "development")
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" && appEnv == "development" {
		appEnv = "production"
	}

	return &Config{
		AppName:  getEnv("APP_NAME", "vlapp"),
		AppEnv:   appEnv,
		AppPort:  port,
		Database: dbConfig,
		Redis:    redisConfig,
		Session:  sessionConfig,
		Email:    emailConfig,
		Storage:  storageConfig,
		Metrics: MetricsConfig{
			Enabled: metricsEnabled,
		},
	}, nil
}

func loadPort() (int, error) {
	if portStr := os.Getenv("PORT"); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return 0, fmt.Errorf("PORT inválido: %w", err)
		}
		return port, nil
	}

	port, err := strconv.Atoi(getEnv("APP_PORT", "8080"))
	if err != nil {
		return 0, fmt.Errorf("APP_PORT inválido: %w", err)
	}
	return port, nil
}

func loadDatabaseConfig() (DatabaseConfig, error) {
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		return parseDatabaseURL(databaseURL)
	}

	dbPort, err := strconv.Atoi(getEnv("DB_PORT", "5432"))
	if err != nil {
		return DatabaseConfig{}, fmt.Errorf("DB_PORT inválido: %w", err)
	}

	return DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     dbPort,
		User:     getEnv("DB_USER", "vlapp"),
		Password: getEnv("DB_PASSWORD", "vlapp_secret"),
		Name:     getEnv("DB_NAME", "vlapp"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}, nil
}

func parseDatabaseURL(raw string) (DatabaseConfig, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL inválida: %w", err)
	}

	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL debe usar esquema postgres o postgresql")
	}

	password, _ := u.User.Password()
	user := u.User.Username()
	if user == "" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL sin usuario")
	}

	host := u.Hostname()
	if host == "" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL sin host")
	}

	port := 5432
	if portStr := u.Port(); portStr != "" {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			return DatabaseConfig{}, fmt.Errorf("DATABASE_URL puerto inválido: %w", err)
		}
	}

	dbName := strings.TrimPrefix(u.Path, "/")
	if dbName == "" {
		return DatabaseConfig{}, fmt.Errorf("DATABASE_URL sin nombre de base de datos")
	}

	sslMode := u.Query().Get("sslmode")
	if sslMode == "" {
		sslMode = "require"
	}

	return DatabaseConfig{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Name:     dbName,
		SSLMode:  sslMode,
	}, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// RedactedDSN returns a safe DSN string for logs (password hidden).
func (c *Config) RedactedDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=*** dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
