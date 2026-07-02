package httputil

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func JSONError(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{
		"statusCode": code,
		"message":    message,
	})
}

func HandleServiceError(c *gin.Context, err error, notFound error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, notFound) {
		JSONError(c, http.StatusNotFound, err.Error())
		return true
	}
	JSONError(c, http.StatusInternalServerError, err.Error())
	return true
}

func BadRequest(c *gin.Context, err error) {
	JSONError(c, http.StatusBadRequest, err.Error())
}
