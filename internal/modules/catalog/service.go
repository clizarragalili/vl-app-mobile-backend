package catalog

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindAllCurrencies(ctx context.Context) ([]Currency, error) {
	return s.repo.FindAllCurrencies(ctx)
}

func (s *Service) FindCurrencyByID(ctx context.Context, id string) (Currency, error) {
	return s.repo.FindCurrencyByID(ctx, id)
}

func (s *Service) CreateCurrency(ctx context.Context, dto CreateCurrencyDTO) (Currency, error) {
	return s.repo.CreateCurrency(ctx, dto)
}

func (s *Service) UpdateCurrency(ctx context.Context, id string, dto UpdateCurrencyDTO) (Currency, error) {
	return s.repo.UpdateCurrency(ctx, id, dto)
}

func (s *Service) FindAllPaymentStatuses(ctx context.Context) ([]PaymentStatus, error) {
	return s.repo.FindAllPaymentStatuses(ctx)
}

func (s *Service) FindPaymentStatusByID(ctx context.Context, id int) (PaymentStatus, error) {
	return s.repo.FindPaymentStatusByID(ctx, id)
}
