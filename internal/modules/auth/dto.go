package auth

import "time"

type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	User      UserInfo  `json:"user"`
}

type UserInfo struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
}

type SessionResponse struct {
	UserID         string    `json:"userId"`
	Email          string    `json:"email"`
	FullName       string    `json:"fullName"`
	LastActivityAt time.Time `json:"lastActivityAt"`
}

type RevokeAllResponse struct {
	RevokedSessions int `json:"revokedSessions"`
}
