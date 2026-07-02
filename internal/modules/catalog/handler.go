package catalog

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/httputil"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListCurrencies(c *gin.Context) {
	items, err := h.service.FindAllCurrencies(c.Request.Context())
	if httputil.HandleServiceError(c, err, ErrCurrencyNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetCurrency(c *gin.Context) {
	item, err := h.service.FindCurrencyByID(c.Request.Context(), c.Param("id"))
	if httputil.HandleServiceError(c, err, ErrCurrencyNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateCurrency(c *gin.Context) {
	var dto CreateCurrencyDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.CreateCurrency(c.Request.Context(), dto)
	if httputil.HandleServiceError(c, err, ErrCurrencyNotFound) {
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateCurrency(c *gin.Context) {
	var dto UpdateCurrencyDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}
	item, err := h.service.UpdateCurrency(c.Request.Context(), c.Param("id"), dto)
	if httputil.HandleServiceError(c, err, ErrCurrencyNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) ListPaymentStatuses(c *gin.Context) {
	items, err := h.service.FindAllPaymentStatuses(c.Request.Context())
	if httputil.HandleServiceError(c, err, ErrStatusNotFound) {
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetPaymentStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		httputil.JSONError(c, http.StatusBadRequest, "invalid status id")
		return
	}
	item, err := h.service.FindPaymentStatusByID(c.Request.Context(), id)
	if httputil.HandleServiceError(c, err, ErrStatusNotFound) {
		return
	}
	c.JSON(http.StatusOK, item)
}
