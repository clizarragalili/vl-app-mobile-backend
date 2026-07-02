package booking

import "time"

type Booking struct {
	ID            string    `json:"id"`
	UserID        string    `json:"userId"`
	PackageID     string    `json:"packageId"`
	BookingCode   string    `json:"bookingCode"`
	DepartureDate time.Time `json:"departureDate"`
	ReturnDate    time.Time `json:"returnDate"`
	Adults        int       `json:"adults"`
	Children      int       `json:"children"`
	Infants       int       `json:"infants"`
	TotalAmount   float64   `json:"totalAmount"`
	Status        string    `json:"status"`
	BookedAt      time.Time `json:"bookedAt"`
}

type BookingTraveler struct {
	ID               string     `json:"id"`
	BookingID        string     `json:"bookingId"`
	FullName         string     `json:"fullName"`
	FirstName        *string    `json:"firstName,omitempty"`
	MiddleName       *string    `json:"middleName,omitempty"`
	LastName         *string    `json:"lastName,omitempty"`
	MaternalLastName *string    `json:"maternalLastName,omitempty"`
	BirthDate        *time.Time `json:"birthDate,omitempty"`
	Nationality      *string    `json:"nationality,omitempty"`
	Passport         *string    `json:"passport,omitempty"`
	Age              *int       `json:"age,omitempty"`
	Visa             *string    `json:"visa,omitempty"`
	TravelerType     string     `json:"travelerType"`
}

type BookingItineraryItem struct {
	ID                 string     `json:"id"`
	BookingID          string     `json:"bookingId"`
	PackageItineraryID string     `json:"packageItineraryId"`
	Status             string     `json:"status"`
	StartsAt           *time.Time `json:"startsAt,omitempty"`
	EndsAt             *time.Time `json:"endsAt,omitempty"`
	MeetingPoint       *string    `json:"meetingPoint,omitempty"`
	Notes              *string    `json:"notes,omitempty"`
	VoucherURL         *string    `json:"voucherUrl,omitempty"`
}

type FlightTicket struct {
	ID                string    `json:"id"`
	BookingID         string    `json:"bookingId"`
	Airline           string    `json:"airline"`
	FlightNumber      string    `json:"flightNumber"`
	FlightBookingCode *string   `json:"flightBookingCode,omitempty"`
	Origin            string    `json:"origin"`
	Destination       string    `json:"destination"`
	DepartureAt       time.Time `json:"departureAt"`
	ArrivalAt         time.Time `json:"arrivalAt"`
	Seat              *string   `json:"seat,omitempty"`
}

type FlightLayover struct {
	ID              string     `json:"id"`
	FlightTicketID  string     `json:"flightTicketId"`
	LayoverOrder    int        `json:"layoverOrder"`
	Airport         string     `json:"airport"`
	ArrivalAt       *time.Time `json:"arrivalAt,omitempty"`
	DepartureAt     *time.Time `json:"departureAt,omitempty"`
	DurationMinutes *int       `json:"durationMinutes,omitempty"`
}

type HotelVoucher struct {
	ID               string    `json:"id"`
	BookingID        string    `json:"bookingId"`
	HotelName        string    `json:"hotelName"`
	Address          *string   `json:"address,omitempty"`
	CheckInAt        time.Time `json:"checkInAt"`
	CheckOutAt       time.Time `json:"checkOutAt"`
	ConfirmationCode *string   `json:"confirmationCode,omitempty"`
}
