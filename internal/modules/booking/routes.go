package booking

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
	return "booking"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	bookings := router.Group("/bookings")
	{
		bookings.GET("", m.handler.FindAll)
		bookings.POST("", m.handler.Create)
		bookings.GET("/:id", m.handler.FindOne)
		bookings.PUT("/:id", m.handler.Update)
		bookings.DELETE("/:id", m.handler.Delete)

		bookings.GET("/:id/travelers", m.handler.ListTravelers)
		bookings.POST("/:id/travelers", m.handler.CreateTraveler)
		bookings.DELETE("/:id/travelers/:itemId", m.handler.DeleteTraveler)

		bookings.GET("/:id/itinerary-items", m.handler.ListItineraryItems)
		bookings.POST("/:id/itinerary-items", m.handler.CreateItineraryItem)
		bookings.DELETE("/:id/itinerary-items/:itemId", m.handler.DeleteItineraryItem)

		bookings.GET("/:id/flight-tickets", m.handler.ListFlightTickets)
		bookings.POST("/:id/flight-tickets", m.handler.CreateFlightTicket)
		bookings.DELETE("/:id/flight-tickets/:ticketId", m.handler.DeleteFlightTicket)

		bookings.GET("/:id/flight-tickets/:ticketId/layovers", m.handler.ListLayovers)
		bookings.POST("/:id/flight-tickets/:ticketId/layovers", m.handler.CreateLayover)
		bookings.DELETE("/:id/flight-tickets/:ticketId/layovers/:layoverId", m.handler.DeleteLayover)

		bookings.GET("/:id/hotel-vouchers", m.handler.ListHotelVouchers)
		bookings.POST("/:id/hotel-vouchers", m.handler.CreateHotelVoucher)
		bookings.DELETE("/:id/hotel-vouchers/:itemId", m.handler.DeleteHotelVoucher)
	}
}
