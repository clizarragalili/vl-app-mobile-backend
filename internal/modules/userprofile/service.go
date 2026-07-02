package userprofile

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindAll(ctx context.Context) ([]UserProfile, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) FindByID(ctx context.Context, id string) (UserProfile, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) FindByUserID(ctx context.Context, userID string) (UserProfile, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *Service) Create(ctx context.Context, dto CreateUserProfileDTO) (UserProfile, error) {
	return s.repo.Create(ctx, dto)
}

func (s *Service) Update(ctx context.Context, id string, dto UpdateUserProfileDTO) (UserProfile, error) {
	return s.repo.Update(ctx, id, dto)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
