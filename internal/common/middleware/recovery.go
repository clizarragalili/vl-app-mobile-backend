package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Recovery captura panics y responde con 500.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"statusCode": http.StatusInternalServerError,
			"message":    "Error interno del servidor",
		})
	})
}
