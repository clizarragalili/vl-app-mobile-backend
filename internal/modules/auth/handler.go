package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/httputil"
	"github.com/viajeslili/vlapp/internal/common/middleware"
	"github.com/viajeslili/vlapp/internal/common/session"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Login godoc
// @Summary      Iniciar sesión
// @Description  Autentica al usuario y guarda la sesión en Redis
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      auth.LoginDTO  true  "Credenciales"
// @Success      200   {object}  auth.LoginResponse
// @Failure      401   {object}  dto.ErrorResponse
// @Failure      503   {object}  dto.ErrorResponse
// @Router       /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var dto LoginDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}

	resp, err := h.service.Login(c.Request.Context(), dto)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httputil.JSONError(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, ErrUserInactive):
			httputil.JSONError(c, http.StatusForbidden, err.Error())
		case errors.Is(err, ErrEmailNotVerified):
			httputil.JSONError(c, http.StatusForbidden, "email not verified, please check your inbox")
		case errors.Is(err, ErrRedisRequired):
			httputil.JSONError(c, http.StatusServiceUnavailable, err.Error())
		default:
			httputil.JSONError(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Logout godoc
// @Summary      Cerrar sesión
// @Description  Elimina la sesión actual del usuario
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      204  "No Content"
// @Failure      401  {object}  dto.ErrorResponse
// @Router       /auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	token := middleware.BearerTokenFromHeader(c.GetHeader("Authorization"))
	if token == "" {
		httputil.JSONError(c, http.StatusUnauthorized, "authorization token required")
		return
	}

	if err := h.service.Logout(c.Request.Context(), token); err != nil {
		if errors.Is(err, ErrRedisRequired) {
			httputil.JSONError(c, http.StatusServiceUnavailable, err.Error())
			return
		}
		httputil.JSONError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.Status(http.StatusNoContent)
}

// Me godoc
// @Summary      Sesión actual
// @Description  Devuelve la sesión activa y renueva la actividad
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  auth.SessionResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Router       /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	token := middleware.BearerTokenFromHeader(c.GetHeader("Authorization"))
	if token == "" {
		httputil.JSONError(c, http.StatusUnauthorized, "authorization token required")
		return
	}

	resp, err := h.service.Me(c.Request.Context(), token)
	if err != nil {
		status := http.StatusUnauthorized
		message := "invalid session"
		switch {
		case errors.Is(err, session.ErrIdleTimeout):
			message = "session expired due to inactivity, please login again"
		case errors.Is(err, session.ErrMaxTTLExpired):
			message = "session expired, please login again"
		case errors.Is(err, session.ErrNotFound):
			message = "session not found"
		case errors.Is(err, ErrRedisRequired):
			status = http.StatusServiceUnavailable
			message = err.Error()
		default:
			status = http.StatusInternalServerError
			message = err.Error()
		}
		httputil.JSONError(c, status, message)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// RevokeAllSessions godoc
// @Summary      Cerrar todas las sesiones
// @Description  Revoca todas las sesiones activas (requiere X-Admin-Key)
// @Tags         auth
// @Produce      json
// @Param        X-Admin-Key  header  string  true  "Clave de administrador"
// @Success      200  {object}  auth.RevokeAllResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      503  {object}  dto.ErrorResponse
// @Router       /auth/sessions [delete]
func (h *Handler) RevokeAllSessions(c *gin.Context) {
	count, err := h.service.RevokeAllSessions(c.Request.Context(), c.GetHeader("X-Admin-Key"))
	if err != nil {
		switch {
		case errors.Is(err, ErrUnauthorizedAdmin):
			httputil.JSONError(c, http.StatusUnauthorized, err.Error())
		case errors.Is(err, ErrRedisRequired):
			httputil.JSONError(c, http.StatusServiceUnavailable, err.Error())
		default:
			httputil.JSONError(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, RevokeAllResponse{RevokedSessions: count})
}
