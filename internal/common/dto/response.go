package dto

// ErrorResponse respuesta estándar de error para Swagger.
type ErrorResponse struct {
	StatusCode int    `json:"statusCode" example:"400"`
	Message    string `json:"message" example:"descripción del error"`
}
