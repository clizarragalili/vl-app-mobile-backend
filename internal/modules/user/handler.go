package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/email"
	"github.com/viajeslili/vlapp/internal/common/httputil"
)

// Handler recibe HTTP requests.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// FindAll godoc
// @Summary      Listar usuarios
// @Description  Obtiene todos los usuarios registrados
// @Tags         users
// @Produce      json
// @Success      200  {array}   user.User
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /users [get]
func (h *Handler) FindAll(c *gin.Context) {
	users, err := h.service.FindAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, users)
}

// FindOne godoc
// @Summary      Obtener usuario
// @Description  Obtiene un usuario por su ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "UUID del usuario"
// @Success      200  {object}  user.User
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /users/{id} [get]
func (h *Handler) FindOne(c *gin.Context) {
	user, err := h.service.FindByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"statusCode": http.StatusNotFound,
				"message":    err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, user)
}

// Create godoc
// @Summary      Crear usuario
// @Description  Registra un nuevo usuario
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      user.CreateUserDTO  true  "User data"
// @Success      201   {object}  user.User
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /users [post]
func (h *Handler) Create(c *gin.Context) {
	var dto CreateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"statusCode": http.StatusBadRequest,
			"message":    err.Error(),
		})
		return
	}

	user, err := h.service.Create(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, user)
}

// Update godoc
// @Summary      Actualizar usuario
// @Description  Actualiza los datos de un usuario existente
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      string              true  "UUID del usuario"
// @Param        body  body      user.UpdateUserDTO  true  "Datos a actualizar"
// @Success      200   {object}  user.User
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      404   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /users/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	var dto UpdateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"statusCode": http.StatusBadRequest,
			"message":    err.Error(),
		})
		return
	}

	user, err := h.service.Update(c.Request.Context(), c.Param("id"), dto)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"statusCode": http.StatusNotFound,
				"message":    err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, user)
}

// Delete godoc
// @Summary      Eliminar usuario
// @Description  Elimina un usuario por su ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "UUID del usuario"
// @Success      204  "No Content"
// @Failure      404  {object}  dto.ErrorResponse
// @Failure      500  {object}  dto.ErrorResponse
// @Router       /users/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	err := h.service.Delete(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"statusCode": http.StatusNotFound,
				"message":    err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    err.Error(),
		})
		return
	}
	c.Status(http.StatusNoContent)
}

// VerifyEmail godoc
// @Summary      Verificar correo
// @Description  Marca email_verified en true usando el token del correo
// @Tags         users
// @Produce      json
// @Param        token  query  string  true  "Token de verificación"
// @Success      200    {object}  user.User
// @Failure      400    {object}  dto.ErrorResponse
// @Router       /users/verify-email [get]
func (h *Handler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		httputil.JSONError(c, http.StatusBadRequest, "token is required")
		return
	}

	user, err := h.service.VerifyEmail(c.Request.Context(), token)
	if err != nil {
		if errors.Is(err, email.ErrVerificationNotFound) {
			httputil.JSONError(c, http.StatusBadRequest, "invalid or expired verification token")
			return
		}
		httputil.JSONError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, user)
}

// ResendVerification godoc
// @Summary      Reenviar verificación
// @Description  Reenvía el correo de verificación si la cuenta existe y no está verificada
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body  user.ResendVerificationDTO  true  "Email"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  dto.ErrorResponse
// @Router       /users/resend-verification [post]
func (h *Handler) ResendVerification(c *gin.Context) {
	var dto ResendVerificationDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		httputil.BadRequest(c, err)
		return
	}

	if err := h.service.ResendVerification(c.Request.Context(), dto.Email); err != nil {
		httputil.JSONError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "if the email exists and is not verified, a verification link was sent",
	})
}
