package catalog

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
	return "catalog"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	currencies := router.Group("/currencies")
	{
		currencies.GET("", m.handler.ListCurrencies)
		currencies.GET("/:id", m.handler.GetCurrency)
		currencies.POST("", m.handler.CreateCurrency)
		currencies.PUT("/:id", m.handler.UpdateCurrency)
	}

	statuses := router.Group("/payment-statuses")
	{
		statuses.GET("", m.handler.ListPaymentStatuses)
		statuses.GET("/:id", m.handler.GetPaymentStatus)
	}
}
