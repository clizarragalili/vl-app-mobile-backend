package module

import "github.com/gin-gonic/gin"

// Module define el contrato de un módulo de la aplicación (equivalente a @Module en NestJS).
type Module interface {
	Name() string
	RegisterRoutes(router *gin.RouterGroup)
}
