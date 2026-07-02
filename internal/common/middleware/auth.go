package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/viajeslili/vlapp/internal/common/session"
)

const (
	ContextSessionKey = "session"
	ContextUserIDKey  = "userId"
	ContextTokenKey   = "sessionToken"
)

// AuthRequired valida Bearer token y aplica timeout por inactividad.
func AuthRequired(store *session.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := BearerTokenFromHeader(c.GetHeader("Authorization"))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"statusCode": http.StatusUnauthorized,
				"message":    "authorization token required",
			})
			return
		}

		data, err := store.Validate(c.Request.Context(), token)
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
			}

			c.AbortWithStatusJSON(status, gin.H{
				"statusCode": status,
				"message":    message,
			})
			return
		}

		c.Set(ContextSessionKey, data)
		c.Set(ContextUserIDKey, data.UserID)
		c.Set(ContextTokenKey, token)
		c.Next()
	}
}

// BearerTokenFromHeader extrae el token Bearer del header Authorization.
func BearerTokenFromHeader(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
