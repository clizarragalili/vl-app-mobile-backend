package payment

import "time"

type CreatePaymentDTO struct {
	UserID           string     `json:"userId" binding:"required,uuid"`
	BookingID        string     `json:"bookingId" binding:"required,uuid"`
	PackageID        string     `json:"packageId" binding:"required,uuid"`
	Description      string     `json:"description" binding:"required,max=500"`
	Amount           float64    `json:"amount" binding:"required"`
	CurrencyID       string     `json:"currencyId" binding:"required,uuid"`
	StatusID         int        `json:"statusId" binding:"required"`
	PaymentReference *string    `json:"paymentReference,omitempty"`
	PaidAt           *time.Time `json:"paidAt,omitempty"`
}

type UpdatePaymentDTO struct {
	Description      *string    `json:"description,omitempty" binding:"omitempty,max=500"`
	Amount           *float64   `json:"amount,omitempty"`
	CurrencyID       *string    `json:"currencyId,omitempty" binding:"omitempty,uuid"`
	StatusID         *int       `json:"statusId,omitempty"`
	PaymentReference *string    `json:"paymentReference,omitempty"`
	PaidAt           *time.Time `json:"paidAt,omitempty"`
}
