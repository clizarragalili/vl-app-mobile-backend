package payment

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
	return "payment"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	payments := router.Group("/payments")
	{
		payments.GET("", m.handler.FindAll)
		payments.POST("", m.handler.Create)
		payments.GET("/user/:userId", m.handler.FindByUser)
		payments.GET("/booking/:bookingId", m.handler.FindByBooking)
		payments.GET("/:id", m.handler.FindOne)
		payments.PUT("/:id", m.handler.Update)
		payments.DELETE("/:id", m.handler.Delete)
	}
}
