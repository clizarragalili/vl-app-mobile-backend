package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler recibe HTTP requests.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Check godoc
// @Summary      Health check
// @Description  Verifica el estado de la API y la conexión a PostgreSQL
// @Tags         health
// @Produce      json
// @Success      200  {object}  health.Status
// @Failure      503  {object}  dto.ErrorResponse
// @Router       /health [get]
func (h *Handler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	status := h.service.Check(ctx)
	code := http.StatusOK
	if status.Status == "degraded" {
		code = http.StatusServiceUnavailable
	}

	c.JSON(code, status)
}
