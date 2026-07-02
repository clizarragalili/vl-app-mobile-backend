package payment

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindAll(ctx context.Context) ([]Payment, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) FindByID(ctx context.Context, id string) (Payment, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) FindByUserID(ctx context.Context, userID string) ([]Payment, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *Service) FindByBookingID(ctx context.Context, bookingID string) ([]Payment, error) {
	return s.repo.FindByBookingID(ctx, bookingID)
}

func (s *Service) Create(ctx context.Context, dto CreatePaymentDTO) (Payment, error) {
	return s.repo.Create(ctx, dto)
}

func (s *Service) Update(ctx context.Context, id string, dto UpdatePaymentDTO) (Payment, error) {
	return s.repo.Update(ctx, id, dto)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
