package payment

import "time"

type Payment struct {
	ID               string     `json:"id"`
	UserID           string     `json:"userId"`
	BookingID        string     `json:"bookingId"`
	PackageID        string     `json:"packageId"`
	Description      string     `json:"description"`
	Amount           float64    `json:"amount"`
	CurrencyID       string     `json:"currencyId"`
	StatusID         int        `json:"statusId"`
	PaymentReference *string    `json:"paymentReference,omitempty"`
	PaidAt           *time.Time `json:"paidAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
}
