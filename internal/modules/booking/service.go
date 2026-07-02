package booking

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindAll(ctx context.Context) ([]Booking, error)           { return s.repo.FindAll(ctx) }
func (s *Service) FindByID(ctx context.Context, id string) (Booking, error) { return s.repo.FindByID(ctx, id) }
func (s *Service) Create(ctx context.Context, dto CreateBookingDTO) (Booking, error) {
	return s.repo.Create(ctx, dto)
}
func (s *Service) Update(ctx context.Context, id string, dto UpdateBookingDTO) (Booking, error) {
	return s.repo.Update(ctx, id, dto)
}
func (s *Service) Delete(ctx context.Context, id string) error { return s.repo.Delete(ctx, id) }

func (s *Service) ListTravelers(ctx context.Context, bookingID string) ([]BookingTraveler, error) {
	return s.repo.ListTravelers(ctx, bookingID)
}
func (s *Service) CreateTraveler(ctx context.Context, bookingID string, dto CreateTravelerDTO) (BookingTraveler, error) {
	return s.repo.CreateTraveler(ctx, bookingID, dto)
}
func (s *Service) DeleteTraveler(ctx context.Context, bookingID, id string) error {
	return s.repo.DeleteTraveler(ctx, bookingID, id)
}

func (s *Service) ListItineraryItems(ctx context.Context, bookingID string) ([]BookingItineraryItem, error) {
	return s.repo.ListItineraryItems(ctx, bookingID)
}
func (s *Service) CreateItineraryItem(ctx context.Context, bookingID string, dto CreateItineraryItemDTO) (BookingItineraryItem, error) {
	return s.repo.CreateItineraryItem(ctx, bookingID, dto)
}
func (s *Service) DeleteItineraryItem(ctx context.Context, bookingID, id string) error {
	return s.repo.DeleteItineraryItem(ctx, bookingID, id)
}

func (s *Service) ListFlightTickets(ctx context.Context, bookingID string) ([]FlightTicket, error) {
	return s.repo.ListFlightTickets(ctx, bookingID)
}
func (s *Service) CreateFlightTicket(ctx context.Context, bookingID string, dto CreateFlightTicketDTO) (FlightTicket, error) {
	return s.repo.CreateFlightTicket(ctx, bookingID, dto)
}
func (s *Service) DeleteFlightTicket(ctx context.Context, bookingID, id string) error {
	return s.repo.DeleteFlightTicket(ctx, bookingID, id)
}

func (s *Service) ListLayovers(ctx context.Context, ticketID string) ([]FlightLayover, error) {
	return s.repo.ListLayovers(ctx, ticketID)
}
func (s *Service) CreateLayover(ctx context.Context, ticketID string, dto CreateLayoverDTO) (FlightLayover, error) {
	return s.repo.CreateLayover(ctx, ticketID, dto)
}
func (s *Service) DeleteLayover(ctx context.Context, ticketID, id string) error {
	return s.repo.DeleteLayover(ctx, ticketID, id)
}

func (s *Service) ListHotelVouchers(ctx context.Context, bookingID string) ([]HotelVoucher, error) {
	return s.repo.ListHotelVouchers(ctx, bookingID)
}
func (s *Service) CreateHotelVoucher(ctx context.Context, bookingID string, dto CreateHotelVoucherDTO) (HotelVoucher, error) {
	return s.repo.CreateHotelVoucher(ctx, bookingID, dto)
}
func (s *Service) DeleteHotelVoucher(ctx context.Context, bookingID, id string) error {
	return s.repo.DeleteHotelVoucher(ctx, bookingID, id)
}
