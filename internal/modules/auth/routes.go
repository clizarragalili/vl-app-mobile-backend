package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/middleware"
	"github.com/viajeslili/vlapp/internal/common/session"
	"github.com/viajeslili/vlapp/internal/config"
	"github.com/viajeslili/vlapp/internal/modules/user"
)

type Module struct {
	handler *Handler
	sessions *session.Store
}

func NewModule(db *database.Pool, sessions *session.Store, cfg config.SessionConfig) *Module {
	userRepo := user.NewRepository(db)
	service := NewService(userRepo, sessions, cfg)
	return &Module{
		handler:  NewHandler(service),
		sessions: sessions,
	}
}

func (m *Module) Name() string {
	return "auth"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	authRequired := middleware.AuthRequired(m.sessions)

	authGroup.POST("/login", m.handler.Login)
	authGroup.DELETE("/sessions", m.handler.RevokeAllSessions)

	protected := authGroup.Group("")
	protected.Use(authRequired)
	{
		protected.POST("/logout", m.handler.Logout)
		protected.GET("/me", m.handler.Me)
	}
}
