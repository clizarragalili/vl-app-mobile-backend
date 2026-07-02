package user

import (
	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/email"
	"github.com/viajeslili/vlapp/internal/common/middleware"
	"github.com/viajeslili/vlapp/internal/common/session"
	"github.com/viajeslili/vlapp/internal/modules/userprofile"
)

// Module agrupa handler, service y repository.
type Module struct {
	handler  *Handler
	sessions *session.Store
}

func NewModule(db *database.Pool, sessions *session.Store, verification *email.Verification) *Module {
	repo := NewRepository(db)
	profileRepo := userprofile.NewRepository(db)
	service := NewService(db, repo, profileRepo, verification)
	return &Module{
		handler:  NewHandler(service),
		sessions: sessions,
	}
}

func (m *Module) Name() string {
	return "user"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	auth := middleware.AuthRequired(m.sessions)
	users := router.Group("/users")
	{
		users.GET("/verify-email", m.handler.VerifyEmail)
		users.POST("/resend-verification", m.handler.ResendVerification)
		users.GET("", auth, m.handler.FindAll)
		users.GET("/:id", auth, m.handler.FindOne)
		users.POST("", m.handler.Create)
		users.PUT("/:id", auth, m.handler.Update)
		users.DELETE("/:id", auth, m.handler.Delete)
	}
}
