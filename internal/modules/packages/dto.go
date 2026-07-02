package packages

import "time"

type CreatePackageDTO struct {
	Name          string     `json:"name" binding:"required,max=255"`
	Destination   string     `json:"destination" binding:"required,max=255"`
	Country       string     `json:"country" binding:"required,max=100"`
	Description   *string    `json:"description,omitempty"`
	Days          *int       `json:"days,omitempty"`
	Nights        *int       `json:"nights,omitempty"`
	OriginalPrice *float64   `json:"originalPrice,omitempty"`
	CurrentPrice  float64    `json:"currentPrice" binding:"required"`
	IsPromotional *bool      `json:"isPromotional,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	Active        *bool      `json:"active,omitempty"`
}

type UpdatePackageDTO struct {
	Name          *string    `json:"name,omitempty" binding:"omitempty,max=255"`
	Destination   *string    `json:"destination,omitempty" binding:"omitempty,max=255"`
	Country       *string    `json:"country,omitempty" binding:"omitempty,max=100"`
	Description   *string    `json:"description,omitempty"`
	Days          *int       `json:"days,omitempty"`
	Nights        *int       `json:"nights,omitempty"`
	OriginalPrice *float64   `json:"originalPrice,omitempty"`
	CurrentPrice  *float64   `json:"currentPrice,omitempty"`
	IsPromotional *bool      `json:"isPromotional,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	Active        *bool      `json:"active,omitempty"`
}

type CreateImageDTO struct {
	ImageURL  string  `json:"imageUrl"`
	ObjectKey *string `json:"-"`
	SortOrder *int    `json:"sortOrder,omitempty"`
}

type CreateInclusionDTO struct {
	Description string `json:"description" binding:"required,max=500"`
}

type CreateRequirementDTO struct {
	Description string `json:"description" binding:"required,max=500"`
}

type CreateClauseDTO struct {
	Title       string `json:"title" binding:"required,max=255"`
	Description string `json:"description" binding:"required"`
	SortOrder   *int   `json:"sortOrder,omitempty"`
}

type CreateItineraryDTO struct {
	DayNumber   int     `json:"dayNumber" binding:"required,min=1"`
	Title       string  `json:"title" binding:"required,max=255"`
	Description *string `json:"description,omitempty"`
}

type CreateReviewDTO struct {
	UserID  string  `json:"userId" binding:"required,uuid"`
	Rating  int     `json:"rating" binding:"required,min=1,max=5"`
	Comment *string `json:"comment,omitempty"`
}

type CreateHotelDTO struct {
	HotelName   string  `json:"hotelName" binding:"required,max=255"`
	StarRating  *int    `json:"starRating,omitempty" binding:"omitempty,min=1,max=5"`
	MealPlan    *string `json:"mealPlan,omitempty"`
	Zone        *string `json:"zone,omitempty"`
	Description *string `json:"description,omitempty"`
}

type CreateAmenityDTO struct {
	Name string `json:"name" binding:"required,max=255"`
}
