package config

import "fmt"

type StorageConfig struct {
	Enabled         bool
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	Endpoint        string
	PublicBaseURL   string
	Prefix          string
	MaxUploadBytes  int64
	ForcePathStyle  bool
}

func loadStorageConfig() (StorageConfig, error) {
	enabled, err := parseBoolEnv("S3_ENABLED", false)
	if err != nil {
		return StorageConfig{}, err
	}

	maxMB, err := parseIntEnv("S3_MAX_UPLOAD_MB", 5)
	if err != nil {
		return StorageConfig{}, err
	}
	if maxMB <= 0 {
		return StorageConfig{}, fmt.Errorf("S3_MAX_UPLOAD_MB debe ser mayor a 0")
	}

	forcePathStyle, err := parseBoolEnv("S3_FORCE_PATH_STYLE", false)
	if err != nil {
		return StorageConfig{}, err
	}

	prefix := getEnv("S3_PREFIX", "uploads")
	if prefix != "" && prefix[len(prefix)-1] == '/' {
		prefix = prefix[:len(prefix)-1]
	}

	return StorageConfig{
		Enabled:         enabled,
		Region:          getEnv("AWS_REGION", getEnv("S3_REGION", "us-east-1")),
		AccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
		SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		Bucket:          getEnv("S3_BUCKET", ""),
		Endpoint:        getEnv("S3_ENDPOINT", ""),
		PublicBaseURL:   getEnv("S3_PUBLIC_BASE_URL", ""),
		Prefix:          prefix,
		MaxUploadBytes:  int64(maxMB) * 1024 * 1024,
		ForcePathStyle:  forcePathStyle,
	}, nil
}
