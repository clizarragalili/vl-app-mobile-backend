package catalog

import "time"

type Currency struct {
	ID            string    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Symbol        string    `json:"symbol"`
	DecimalPlaces int16     `json:"decimalPlaces"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"createdAt"`
}

type PaymentStatus struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}
