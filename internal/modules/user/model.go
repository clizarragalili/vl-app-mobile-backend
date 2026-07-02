package user

import (
	"time"
)

// User representa la entidad de autenticación y acceso.
type User struct {
	ID                string     `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	FullName          string     `json:"fullName" example:"John Doe"`
	Email             string     `json:"email" example:"user@example.com"`
	AuthProvider      string     `json:"authProvider" example:"email"`
	ProviderID        *string    `json:"providerId,omitempty"`
	IsEmailPrivate    bool       `json:"isEmailPrivate"`
	EmailVerified     bool       `json:"emailVerified"`
	AcceptsCookies    bool       `json:"acceptsCookies"`
	MembershipPoints  int        `json:"membershipPoints"`
	AcceptsTerms      bool       `json:"acceptsTerms"`
	TermsAcceptedAt   *time.Time `json:"termsAcceptedAt,omitempty"`
	RegisteredAt      time.Time  `json:"registeredAt"`
	LastAccessAt      *time.Time `json:"lastAccessAt,omitempty"`
	Active            bool       `json:"active"`
}
