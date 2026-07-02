package packages

import "time"

type Package struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Destination   string     `json:"destination"`
	Country       string     `json:"country"`
	Description   *string    `json:"description,omitempty"`
	Days          int        `json:"days"`
	Nights        int        `json:"nights"`
	OriginalPrice *float64   `json:"originalPrice,omitempty"`
	CurrentPrice  float64    `json:"currentPrice"`
	Rating        float64    `json:"rating"`
	IsPromotional bool       `json:"isPromotional"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	Expired       bool       `json:"expired"`
	Active        bool       `json:"active"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type PackageImage struct {
	ID        string  `json:"id"`
	PackageID string  `json:"packageId"`
	ImageURL  string  `json:"imageUrl"`
	ObjectKey *string `json:"-"`
	SortOrder int     `json:"sortOrder"`
}

type PackageInclusion struct {
	ID          string `json:"id"`
	PackageID   string `json:"packageId"`
	Description string `json:"description"`
}

type PackageRequirement struct {
	ID          string `json:"id"`
	PackageID   string `json:"packageId"`
	Description string `json:"description"`
}

type PackageClause struct {
	ID          string `json:"id"`
	PackageID   string `json:"packageId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

type PackageItinerary struct {
	ID          string  `json:"id"`
	PackageID   string  `json:"packageId"`
	DayNumber   int     `json:"dayNumber"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
}

type PackageReview struct {
	ID         string    `json:"id"`
	PackageID  string    `json:"packageId"`
	UserID     string    `json:"userId"`
	Rating     int       `json:"rating"`
	Comment    *string   `json:"comment,omitempty"`
	ReviewedAt time.Time `json:"reviewedAt"`
}

type PackageHotel struct {
	ID          string  `json:"id"`
	PackageID   string  `json:"packageId"`
	HotelName   string  `json:"hotelName"`
	StarRating  *int    `json:"starRating,omitempty"`
	MealPlan    *string `json:"mealPlan,omitempty"`
	Zone        *string `json:"zone,omitempty"`
	Description *string `json:"description,omitempty"`
}

type HotelAmenity struct {
	ID      string `json:"id"`
	HotelID string `json:"hotelId"`
	Name    string `json:"name"`
}
