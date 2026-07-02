package user

// CreateUserDTO datos de entrada para crear un usuario.
type CreateUserDTO struct {
	FullName       string  `json:"fullName" binding:"required,min=2,max=255" example:"John Doe"`
	Email          string  `json:"email" binding:"required,email" example:"user@example.com"`
	Password       *string `json:"password,omitempty" binding:"omitempty,min=8" example:"SecurePass123"`
	AuthProvider   string  `json:"authProvider" binding:"omitempty,oneof=email google microsoft apple" example:"email"`
	ProviderID     *string `json:"providerId,omitempty" example:"google-oauth-id"`
	AcceptsTerms   bool    `json:"acceptsTerms" example:"true"`
	AcceptsCookies bool    `json:"acceptsCookies" example:"true"`
}

// UpdateUserDTO datos de entrada para actualizar un usuario.
type UpdateUserDTO struct {
	FullName       *string `json:"fullName,omitempty" binding:"omitempty,min=2,max=255" example:"John Doe"`
	Email          *string `json:"email,omitempty" binding:"omitempty,email" example:"user@example.com"`
	IsEmailPrivate *bool   `json:"isEmailPrivate,omitempty"`
	AcceptsCookies *bool   `json:"acceptsCookies,omitempty"`
	Active         *bool   `json:"active,omitempty"`
}

// ResendVerificationDTO solicita reenvío del correo de verificación.
type ResendVerificationDTO struct {
	Email string `json:"email" binding:"required,email" example:"user@example.com"`
}
