package storage

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"github.com/viajeslili/vlapp/internal/config"
)

type Store struct {
	cfg    config.StorageConfig
	client *s3.Client
}

func NewStore(cfg config.StorageConfig) (*Store, error) {
	store := &Store{cfg: cfg}
	if !cfg.Enabled {
		slog.Info("[storage] S3 deshabilitado")
		return store, nil
	}

	if cfg.Bucket == "" {
		return nil, fmt.Errorf("S3_BUCKET es requerido cuando S3_ENABLED=true")
	}
	if cfg.Region == "" {
		return nil, fmt.Errorf("AWS_REGION es requerido cuando S3_ENABLED=true")
	}

	loadOpts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		loadOpts = append(loadOpts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), loadOpts...)
	if err != nil {
		return nil, fmt.Errorf("configurar AWS SDK: %w", err)
	}

	store.client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			o.UsePathStyle = cfg.ForcePathStyle
		}
	})

	slog.Info("[storage] S3 inicializado",
		"bucket", cfg.Bucket,
		"region", cfg.Region,
		"endpoint", cfg.Endpoint,
		"prefix", cfg.Prefix,
	)
	return store, nil
}

func (s *Store) Enabled() bool {
	return s != nil && s.cfg.Enabled && s.client != nil
}

func (s *Store) MaxUploadBytes() int64 {
	if s == nil {
		return 0
	}
	return s.cfg.MaxUploadBytes
}

func (s *Store) PackageImageKey(packageID, ext string) string {
	ext = normalizeExt(ext)
	name := uuid.New().String() + ext
	parts := []string{}
	if prefix := strings.Trim(s.cfg.Prefix, "/"); prefix != "" {
		parts = append(parts, prefix)
	}
	parts = append(parts, "packages", packageID, name)
	return filepath.ToSlash(strings.Join(parts, "/"))
}

func (s *Store) Upload(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	if !s.Enabled() {
		return "", ErrDisabled
	}

	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.cfg.Bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("subir objeto a S3: %w", err)
	}

	return s.publicURL(key), nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	if !s.Enabled() || key == "" {
		return nil
	}

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("eliminar objeto de S3: %w", err)
	}
	return nil
}

func (s *Store) publicURL(key string) string {
	if s.cfg.PublicBaseURL != "" {
		return strings.TrimSuffix(s.cfg.PublicBaseURL, "/") + "/" + key
	}
	if s.cfg.Endpoint != "" {
		base := strings.TrimSuffix(s.cfg.Endpoint, "/")
		if s.cfg.ForcePathStyle {
			return fmt.Sprintf("%s/%s/%s", base, s.cfg.Bucket, key)
		}
	}
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.cfg.Bucket, s.cfg.Region, key)
}

func normalizeExt(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if ext == "" {
		return ".bin"
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}
