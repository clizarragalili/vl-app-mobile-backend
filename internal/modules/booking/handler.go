package booking

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/httputil"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) FindAll(c *gin.Context) {
	items, err := h.service.FindAll(c.Request.Context())
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) FindOne(c *gin.Context) {
	item, err := h.service.FindByID(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreateBookingDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.Create(c.Request.Context(), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	var dto UpdateBookingDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListTravelers(c *gin.Context) {
	items, err := h.service.ListTravelers(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateTraveler(c *gin.Context) {
	var dto CreateTravelerDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateTraveler(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteTraveler(c *gin.Context) {
	if err := h.service.DeleteTraveler(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListItineraryItems(c *gin.Context) {
	items, err := h.service.ListItineraryItems(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateItineraryItem(c *gin.Context) {
	var dto CreateItineraryItemDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateItineraryItem(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteItineraryItem(c *gin.Context) {
	if err := h.service.DeleteItineraryItem(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListFlightTickets(c *gin.Context) {
	items, err := h.service.ListFlightTickets(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateFlightTicket(c *gin.Context) {
	var dto CreateFlightTicketDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateFlightTicket(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteFlightTicket(c *gin.Context) {
	if err := h.service.DeleteFlightTicket(c.Request.Context(), c.Param("id"), c.Param("ticketId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListLayovers(c *gin.Context) {
	items, err := h.service.ListLayovers(c.Request.Context(), c.Param("ticketId"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateLayover(c *gin.Context) {
	var dto CreateLayoverDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateLayover(c.Request.Context(), c.Param("ticketId"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteLayover(c *gin.Context) {
	if err := h.service.DeleteLayover(c.Request.Context(), c.Param("ticketId"), c.Param("layoverId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListHotelVouchers(c *gin.Context) {
	items, err := h.service.ListHotelVouchers(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateHotelVoucher(c *gin.Context) {
	var dto CreateHotelVoucherDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateHotelVoucher(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) DeleteHotelVoucher(c *gin.Context) {
	if err := h.service.DeleteHotelVoucher(c.Request.Context(), c.Param("id"), c.Param("itemId")); httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.Status(http.StatusNoContent)
}
