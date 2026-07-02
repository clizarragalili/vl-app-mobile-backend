package health

// Status respuesta del health check.
type Status struct {
	Status    string `json:"status" example:"ok"`
	Database  string `json:"database" example:"up"`
	Redis     string `json:"redis" example:"up"`
	Timestamp string `json:"timestamp" example:"2026-06-26T12:00:00Z"`
}
