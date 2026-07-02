package catalog

type CreateCurrencyDTO struct {
	Code          string `json:"code" binding:"required,len=3"`
	Name          string `json:"name" binding:"required,max=100"`
	Symbol        string `json:"symbol" binding:"required,max=10"`
	DecimalPlaces *int16 `json:"decimalPlaces,omitempty"`
	Active        *bool  `json:"active,omitempty"`
}

type UpdateCurrencyDTO struct {
	Name          *string `json:"name,omitempty" binding:"omitempty,max=100"`
	Symbol        *string `json:"symbol,omitempty" binding:"omitempty,max=10"`
	DecimalPlaces *int16  `json:"decimalPlaces,omitempty"`
	Active        *bool   `json:"active,omitempty"`
}
