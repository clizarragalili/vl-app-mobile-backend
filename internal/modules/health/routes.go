package health

import (
	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/redis"
)

// Module agrupa handler, service y repository.
type Module struct {
	handler *Handler
}

func NewModule(db *database.Pool, redisClient *redis.Client) *Module {
	service := NewService(db, redisClient)
	return &Module{
		handler: NewHandler(service),
	}
}

func (m *Module) Name() string {
	return "health"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/health", m.handler.Check)
}
