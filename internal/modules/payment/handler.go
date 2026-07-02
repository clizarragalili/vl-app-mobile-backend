package payment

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

func (h *Handler) FindByUser(c *gin.Context) {
	items, err := h.service.FindByUserID(c.Request.Context(), c.Param("userId"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) FindByBooking(c *gin.Context) {
	items, err := h.service.FindByBookingID(c.Request.Context(), c.Param("bookingId"))
	if httputil.HandleServiceError(c, err, ErrNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreatePaymentDTO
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
	var dto UpdatePaymentDTO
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
