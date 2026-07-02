package health

import (
	"context"
	"time"

	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/redis"
)

// Service contiene la lógica de negocio del módulo health.
type Service struct {
	db    *database.Pool
	redis *redis.Client
}

func NewService(db *database.Pool, redisClient *redis.Client) *Service {
	return &Service{db: db, redis: redisClient}
}

func (s *Service) Check(ctx context.Context) Status {
	dbStatus := "up"
	if err := s.db.Ping(ctx); err != nil {
		dbStatus = "down"
	}

	redisStatus := "disabled"
	if s.redis != nil && s.redis.Enabled() {
		redisStatus = "up"
		if err := s.redis.Ping(ctx); err != nil {
			redisStatus = "down"
		}
	}

	overall := "ok"
	if dbStatus == "down" || redisStatus == "down" {
		overall = "degraded"
	}

	return Status{
		Status:    overall,
		Database:  dbStatus,
		Redis:     redisStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}
