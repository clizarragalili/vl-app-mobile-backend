package booking

import "time"

type CreateBookingDTO struct {
	UserID        string    `json:"userId" binding:"required,uuid"`
	PackageID     string    `json:"packageId" binding:"required,uuid"`
	DepartureDate time.Time `json:"departureDate" binding:"required"`
	ReturnDate    time.Time `json:"returnDate" binding:"required"`
	Adults        *int      `json:"adults,omitempty"`
	Children      *int      `json:"children,omitempty"`
	Infants       *int      `json:"infants,omitempty"`
	TotalAmount   float64   `json:"totalAmount" binding:"required"`
	Status        *string   `json:"status,omitempty"`
}

type UpdateBookingDTO struct {
	DepartureDate *time.Time `json:"departureDate,omitempty"`
	ReturnDate    *time.Time `json:"returnDate,omitempty"`
	Adults        *int       `json:"adults,omitempty"`
	Children      *int       `json:"children,omitempty"`
	Infants       *int       `json:"infants,omitempty"`
	TotalAmount   *float64   `json:"totalAmount,omitempty"`
	Status        *string    `json:"status,omitempty"`
}

type CreateTravelerDTO struct {
	FullName         string     `json:"fullName" binding:"required,max=255"`
	FirstName        *string    `json:"firstName,omitempty"`
	MiddleName       *string    `json:"middleName,omitempty"`
	LastName         *string    `json:"lastName,omitempty"`
	MaternalLastName *string    `json:"maternalLastName,omitempty"`
	BirthDate        *time.Time `json:"birthDate,omitempty"`
	Nationality      *string    `json:"nationality,omitempty"`
	Passport         *string    `json:"passport,omitempty"`
	Age              *int       `json:"age,omitempty"`
	Visa             *string    `json:"visa,omitempty"`
	TravelerType     *string    `json:"travelerType,omitempty"`
}

type CreateItineraryItemDTO struct {
	PackageItineraryID string     `json:"packageItineraryId" binding:"required,uuid"`
	Status             *string    `json:"status,omitempty"`
	StartsAt           *time.Time `json:"startsAt,omitempty"`
	EndsAt             *time.Time `json:"endsAt,omitempty"`
	MeetingPoint       *string    `json:"meetingPoint,omitempty"`
	Notes              *string    `json:"notes,omitempty"`
	VoucherURL         *string    `json:"voucherUrl,omitempty"`
}

type CreateFlightTicketDTO struct {
	Airline           string    `json:"airline" binding:"required"`
	FlightNumber      string    `json:"flightNumber" binding:"required"`
	FlightBookingCode *string   `json:"flightBookingCode,omitempty"`
	Origin            string    `json:"origin" binding:"required"`
	Destination       string    `json:"destination" binding:"required"`
	DepartureAt       time.Time `json:"departureAt" binding:"required"`
	ArrivalAt         time.Time `json:"arrivalAt" binding:"required"`
	Seat              *string   `json:"seat,omitempty"`
}

type CreateLayoverDTO struct {
	LayoverOrder    int        `json:"layoverOrder" binding:"required,min=1"`
	Airport         string     `json:"airport" binding:"required"`
	ArrivalAt       *time.Time `json:"arrivalAt,omitempty"`
	DepartureAt     *time.Time `json:"departureAt,omitempty"`
	DurationMinutes *int       `json:"durationMinutes,omitempty"`
}

type CreateHotelVoucherDTO struct {
	HotelName        string    `json:"hotelName" binding:"required"`
	Address          *string   `json:"address,omitempty"`
	CheckInAt        time.Time `json:"checkInAt" binding:"required"`
	CheckOutAt       time.Time `json:"checkOutAt" binding:"required"`
	ConfirmationCode *string   `json:"confirmationCode,omitempty"`
}
