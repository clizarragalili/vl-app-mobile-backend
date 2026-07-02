package packages

import (
	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/storage"
)

type Module struct {
	handler *Handler
}

func NewModule(db *database.Pool, store *storage.Store) *Module {
	repo := NewRepository(db)
	service := NewService(repo, store)
	return &Module{handler: NewHandler(service)}
}

func (m *Module) Name() string {
	return "packages"
}

func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	pkgs := router.Group("/packages")
	{
		pkgs.GET("", m.handler.FindAll)
		pkgs.POST("", m.handler.Create)
		pkgs.GET("/:id", m.handler.FindOne)
		pkgs.PUT("/:id", m.handler.Update)
		pkgs.DELETE("/:id", m.handler.Delete)

		pkgs.GET("/:id/images", m.handler.ListImages)
		pkgs.POST("/:id/images", m.handler.CreateImage)
		pkgs.DELETE("/:id/images/:imageId", m.handler.DeleteImage)

		pkgs.GET("/:id/inclusions", m.handler.ListInclusions)
		pkgs.POST("/:id/inclusions", m.handler.CreateInclusion)
		pkgs.DELETE("/:id/inclusions/:itemId", m.handler.DeleteInclusion)

		pkgs.GET("/:id/requirements", m.handler.ListRequirements)
		pkgs.POST("/:id/requirements", m.handler.CreateRequirement)
		pkgs.DELETE("/:id/requirements/:itemId", m.handler.DeleteRequirement)

		pkgs.GET("/:id/clauses", m.handler.ListClauses)
		pkgs.POST("/:id/clauses", m.handler.CreateClause)
		pkgs.DELETE("/:id/clauses/:itemId", m.handler.DeleteClause)

		pkgs.GET("/:id/itinerary", m.handler.ListItinerary)
		pkgs.POST("/:id/itinerary", m.handler.CreateItinerary)
		pkgs.DELETE("/:id/itinerary/:itemId", m.handler.DeleteItinerary)

		pkgs.GET("/:id/reviews", m.handler.ListReviews)
		pkgs.POST("/:id/reviews", m.handler.CreateReview)
		pkgs.DELETE("/:id/reviews/:itemId", m.handler.DeleteReview)

		pkgs.GET("/:id/hotels", m.handler.ListHotels)
		pkgs.POST("/:id/hotels", m.handler.CreateHotel)
		pkgs.DELETE("/:id/hotels/:hotelId", m.handler.DeleteHotel)

		pkgs.GET("/:id/hotels/:hotelId/amenities", m.handler.ListAmenities)
		pkgs.POST("/:id/hotels/:hotelId/amenities", m.handler.CreateAmenity)
		pkgs.DELETE("/:id/hotels/:hotelId/amenities/:amenityId", m.handler.DeleteAmenity)
	}
}
