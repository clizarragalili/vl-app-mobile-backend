package userprofile

import "time"

type CreateUserProfileDTO struct {
	UserID            string     `json:"userId" binding:"required,uuid"`
	Phone             *string    `json:"phone,omitempty"`
	BirthDate         *time.Time `json:"birthDate,omitempty"`
	Nationality       *string    `json:"nationality,omitempty"`
	Passport          *string    `json:"passport,omitempty"`
	Address           *string    `json:"address,omitempty"`
	City              *string    `json:"city,omitempty"`
	State             *string    `json:"state,omitempty"`
	Country           *string    `json:"country,omitempty"`
	PostalCode        *string    `json:"postalCode,omitempty"`
	ProfilePhotoURL   *string    `json:"profilePhotoUrl,omitempty"`
	ProfileComplete   *bool      `json:"profileComplete,omitempty"`
	Longitude         *string    `json:"longitude,omitempty"`
	Latitude          *string    `json:"latitude,omitempty"`
	Altitude          *string    `json:"altitude,omitempty"`
	LocationPrecision *string    `json:"locationPrecision,omitempty"`
	LocationAccuracy  *string    `json:"locationAccuracy,omitempty"`
	AltitudeAccuracy  *string    `json:"altitudeAccuracy,omitempty"`
	Heading           *string    `json:"heading,omitempty"`
	Speed             *string    `json:"speed,omitempty"`
	LocationTimestamp *time.Time `json:"locationTimestamp,omitempty"`
	LocationProvider  *string    `json:"locationProvider,omitempty"`
}

type UpdateUserProfileDTO struct {
	Phone             *string    `json:"phone,omitempty"`
	BirthDate         *time.Time `json:"birthDate,omitempty"`
	Nationality       *string    `json:"nationality,omitempty"`
	Passport          *string    `json:"passport,omitempty"`
	Address           *string    `json:"address,omitempty"`
	City              *string    `json:"city,omitempty"`
	State             *string    `json:"state,omitempty"`
	Country           *string    `json:"country,omitempty"`
	PostalCode        *string    `json:"postalCode,omitempty"`
	ProfilePhotoURL   *string    `json:"profilePhotoUrl,omitempty"`
	ProfileComplete   *bool      `json:"profileComplete,omitempty"`
	Longitude         *string    `json:"longitude,omitempty"`
	Latitude          *string    `json:"latitude,omitempty"`
	Altitude          *string    `json:"altitude,omitempty"`
	LocationPrecision *string    `json:"locationPrecision,omitempty"`
	LocationAccuracy  *string    `json:"locationAccuracy,omitempty"`
	AltitudeAccuracy  *string    `json:"altitudeAccuracy,omitempty"`
	Heading           *string    `json:"heading,omitempty"`
	Speed             *string    `json:"speed,omitempty"`
	LocationTimestamp *time.Time `json:"locationTimestamp,omitempty"`
	LocationProvider  *string    `json:"locationProvider,omitempty"`
}
