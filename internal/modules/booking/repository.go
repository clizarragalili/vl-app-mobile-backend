package booking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/viajeslili/vlapp/internal/common/database"
)

var ErrNotFound = errors.New("booking not found")

const bookingColumns = `
	id, user_id, package_id, booking_code, departure_date, return_date,
	adults, children, infants, total_amount, status, booked_at
`

type Repository struct {
	db *database.Pool
}

func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

func generateBookingCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "VL-" + hex.EncodeToString(b), nil
}

func scanBooking(row pgx.Row) (Booking, error) {
	var b Booking
	err := row.Scan(
		&b.ID, &b.UserID, &b.PackageID, &b.BookingCode, &b.DepartureDate, &b.ReturnDate,
		&b.Adults, &b.Children, &b.Infants, &b.TotalAmount, &b.Status, &b.BookedAt,
	)
	return b, err
}

func (r *Repository) FindAll(ctx context.Context) ([]Booking, error) {
	rows, err := r.db.Query(ctx, `SELECT `+bookingColumns+` FROM bookings ORDER BY booked_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (Booking, error) {
	b, err := scanBooking(r.db.QueryRow(ctx, `SELECT `+bookingColumns+` FROM bookings WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	return b, err
}

func (r *Repository) Create(ctx context.Context, dto CreateBookingDTO) (Booking, error) {
	code, err := generateBookingCode()
	if err != nil {
		return Booking{}, err
	}

	adults, children, infants := 1, 0, 0
	if dto.Adults != nil {
		adults = *dto.Adults
	}
	if dto.Children != nil {
		children = *dto.Children
	}
	if dto.Infants != nil {
		infants = *dto.Infants
	}
	status := "pending"
	if dto.Status != nil {
		status = *dto.Status
	}

	b, err := scanBooking(r.db.QueryRow(ctx, `
		INSERT INTO bookings (
			user_id, package_id, booking_code, departure_date, return_date,
			adults, children, infants, total_amount, status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING `+bookingColumns,
		dto.UserID, dto.PackageID, code, dto.DepartureDate, dto.ReturnDate,
		adults, children, infants, dto.TotalAmount, status,
	))
	return b, err
}

func (r *Repository) Update(ctx context.Context, id string, dto UpdateBookingDTO) (Booking, error) {
	b, err := scanBooking(r.db.QueryRow(ctx, `
		UPDATE bookings SET
			departure_date = COALESCE($2, departure_date),
			return_date = COALESCE($3, return_date),
			adults = COALESCE($4, adults),
			children = COALESCE($5, children),
			infants = COALESCE($6, infants),
			total_amount = COALESCE($7, total_amount),
			status = COALESCE($8, status)
		WHERE id = $1
		RETURNING `+bookingColumns,
		id, dto.DepartureDate, dto.ReturnDate, dto.Adults, dto.Children, dto.Infants, dto.TotalAmount, dto.Status,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return Booking{}, ErrNotFound
	}
	return b, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM bookings WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListTravelers(ctx context.Context, bookingID string) ([]BookingTraveler, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, booking_id, full_name, first_name, middle_name, last_name, maternal_last_name,
			birth_date, nationality, passport, age, visa, traveler_type
		FROM booking_travelers WHERE booking_id = $1
	`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []BookingTraveler
	for rows.Next() {
		var t BookingTraveler
		if err := rows.Scan(
			&t.ID, &t.BookingID, &t.FullName, &t.FirstName, &t.MiddleName, &t.LastName, &t.MaternalLastName,
			&t.BirthDate, &t.Nationality, &t.Passport, &t.Age, &t.Visa, &t.TravelerType,
		); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (r *Repository) CreateTraveler(ctx context.Context, bookingID string, dto CreateTravelerDTO) (BookingTraveler, error) {
	travelerType := "adult"
	if dto.TravelerType != nil {
		travelerType = *dto.TravelerType
	}
	var t BookingTraveler
	err := r.db.QueryRow(ctx, `
		INSERT INTO booking_travelers (
			booking_id, full_name, first_name, middle_name, last_name, maternal_last_name,
			birth_date, nationality, passport, age, visa, traveler_type
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id, booking_id, full_name, first_name, middle_name, last_name, maternal_last_name,
			birth_date, nationality, passport, age, visa, traveler_type
	`, bookingID, dto.FullName, dto.FirstName, dto.MiddleName, dto.LastName, dto.MaternalLastName,
		dto.BirthDate, dto.Nationality, dto.Passport, dto.Age, dto.Visa, travelerType,
	).Scan(
		&t.ID, &t.BookingID, &t.FullName, &t.FirstName, &t.MiddleName, &t.LastName, &t.MaternalLastName,
		&t.BirthDate, &t.Nationality, &t.Passport, &t.Age, &t.Visa, &t.TravelerType,
	)
	return t, err
}

func (r *Repository) DeleteTraveler(ctx context.Context, bookingID, id string) error {
	return r.deleteByBooking(ctx, "booking_travelers", bookingID, id)
}

func (r *Repository) ListItineraryItems(ctx context.Context, bookingID string) ([]BookingItineraryItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, booking_id, package_itinerary_id, status, starts_at, ends_at, meeting_point, notes, voucher_url
		FROM booking_itinerary WHERE booking_id = $1
	`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []BookingItineraryItem
	for rows.Next() {
		var item BookingItineraryItem
		if err := rows.Scan(
			&item.ID, &item.BookingID, &item.PackageItineraryID, &item.Status,
			&item.StartsAt, &item.EndsAt, &item.MeetingPoint, &item.Notes, &item.VoucherURL,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateItineraryItem(ctx context.Context, bookingID string, dto CreateItineraryItemDTO) (BookingItineraryItem, error) {
	status := "scheduled"
	if dto.Status != nil {
		status = *dto.Status
	}
	var item BookingItineraryItem
	err := r.db.QueryRow(ctx, `
		INSERT INTO booking_itinerary (
			booking_id, package_itinerary_id, status, starts_at, ends_at, meeting_point, notes, voucher_url
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, booking_id, package_itinerary_id, status, starts_at, ends_at, meeting_point, notes, voucher_url
	`, bookingID, dto.PackageItineraryID, status, dto.StartsAt, dto.EndsAt, dto.MeetingPoint, dto.Notes, dto.VoucherURL,
	).Scan(
		&item.ID, &item.BookingID, &item.PackageItineraryID, &item.Status,
		&item.StartsAt, &item.EndsAt, &item.MeetingPoint, &item.Notes, &item.VoucherURL,
	)
	return item, err
}

func (r *Repository) DeleteItineraryItem(ctx context.Context, bookingID, id string) error {
	return r.deleteByBooking(ctx, "booking_itinerary", bookingID, id)
}

func (r *Repository) ListFlightTickets(ctx context.Context, bookingID string) ([]FlightTicket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, booking_id, airline, flight_number, flight_booking_code, origin, destination, departure_at, arrival_at, seat
		FROM flight_tickets WHERE booking_id = $1
	`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []FlightTicket
	for rows.Next() {
		var item FlightTicket
		if err := rows.Scan(
			&item.ID, &item.BookingID, &item.Airline, &item.FlightNumber, &item.FlightBookingCode,
			&item.Origin, &item.Destination, &item.DepartureAt, &item.ArrivalAt, &item.Seat,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateFlightTicket(ctx context.Context, bookingID string, dto CreateFlightTicketDTO) (FlightTicket, error) {
	var item FlightTicket
	err := r.db.QueryRow(ctx, `
		INSERT INTO flight_tickets (
			booking_id, airline, flight_number, flight_booking_code, origin, destination, departure_at, arrival_at, seat
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, booking_id, airline, flight_number, flight_booking_code, origin, destination, departure_at, arrival_at, seat
	`, bookingID, dto.Airline, dto.FlightNumber, dto.FlightBookingCode, dto.Origin, dto.Destination,
		dto.DepartureAt, dto.ArrivalAt, dto.Seat,
	).Scan(
		&item.ID, &item.BookingID, &item.Airline, &item.FlightNumber, &item.FlightBookingCode,
		&item.Origin, &item.Destination, &item.DepartureAt, &item.ArrivalAt, &item.Seat,
	)
	return item, err
}

func (r *Repository) DeleteFlightTicket(ctx context.Context, bookingID, id string) error {
	return r.deleteByBooking(ctx, "flight_tickets", bookingID, id)
}

func (r *Repository) ListLayovers(ctx context.Context, ticketID string) ([]FlightLayover, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, flight_ticket_id, layover_order, airport, arrival_at, departure_at, duration_minutes
		FROM flight_ticket_layovers WHERE flight_ticket_id = $1 ORDER BY layover_order
	`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []FlightLayover
	for rows.Next() {
		var item FlightLayover
		if err := rows.Scan(&item.ID, &item.FlightTicketID, &item.LayoverOrder, &item.Airport, &item.ArrivalAt, &item.DepartureAt, &item.DurationMinutes); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateLayover(ctx context.Context, ticketID string, dto CreateLayoverDTO) (FlightLayover, error) {
	var item FlightLayover
	err := r.db.QueryRow(ctx, `
		INSERT INTO flight_ticket_layovers (flight_ticket_id, layover_order, airport, arrival_at, departure_at, duration_minutes)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, flight_ticket_id, layover_order, airport, arrival_at, departure_at, duration_minutes
	`, ticketID, dto.LayoverOrder, dto.Airport, dto.ArrivalAt, dto.DepartureAt, dto.DurationMinutes,
	).Scan(&item.ID, &item.FlightTicketID, &item.LayoverOrder, &item.Airport, &item.ArrivalAt, &item.DepartureAt, &item.DurationMinutes)
	return item, err
}

func (r *Repository) DeleteLayover(ctx context.Context, ticketID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM flight_ticket_layovers WHERE id = $1 AND flight_ticket_id = $2`, id, ticketID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListHotelVouchers(ctx context.Context, bookingID string) ([]HotelVoucher, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, booking_id, hotel_name, address, check_in_at, check_out_at, confirmation_code
		FROM hotel_vouchers WHERE booking_id = $1
	`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HotelVoucher
	for rows.Next() {
		var item HotelVoucher
		if err := rows.Scan(&item.ID, &item.BookingID, &item.HotelName, &item.Address, &item.CheckInAt, &item.CheckOutAt, &item.ConfirmationCode); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) CreateHotelVoucher(ctx context.Context, bookingID string, dto CreateHotelVoucherDTO) (HotelVoucher, error) {
	var item HotelVoucher
	err := r.db.QueryRow(ctx, `
		INSERT INTO hotel_vouchers (booking_id, hotel_name, address, check_in_at, check_out_at, confirmation_code)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, booking_id, hotel_name, address, check_in_at, check_out_at, confirmation_code
	`, bookingID, dto.HotelName, dto.Address, dto.CheckInAt, dto.CheckOutAt, dto.ConfirmationCode,
	).Scan(&item.ID, &item.BookingID, &item.HotelName, &item.Address, &item.CheckInAt, &item.CheckOutAt, &item.ConfirmationCode)
	return item, err
}

func (r *Repository) DeleteHotelVoucher(ctx context.Context, bookingID, id string) error {
	return r.deleteByBooking(ctx, "hotel_vouchers", bookingID, id)
}

func (r *Repository) deleteByBooking(ctx context.Context, table, bookingID, id string) error {
	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1 AND booking_id = $2`, table)
	tag, err := r.db.Exec(ctx, query, id, bookingID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
