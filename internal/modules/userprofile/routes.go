package userprofile

import (
	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/database"
)

type Module struct {
	handler *Handler
}

func NewModule(db *database.Pool) *Module {
	repo := NewRepository(db)
	service := NewService(repo)
	return &Module{handler: NewHandler(service)}
}

func (m *Module) Name() string {
	return "userprofile"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	profiles := router.Group("/user-profiles")
	{
		profiles.GET("", m.handler.FindAll)
		profiles.GET("/user/:userId", m.handler.FindByUser)
		profiles.POST("", m.handler.Create)
		profiles.GET("/:id", m.handler.FindOne)
		profiles.PUT("/:id", m.handler.Update)
		profiles.DELETE("/:id", m.handler.Delete)
	}
}
