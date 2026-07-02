package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/viajeslili/vlapp/internal/common/database"
	"github.com/viajeslili/vlapp/internal/common/email"
	"github.com/viajeslili/vlapp/internal/modules/userprofile"
)

// Service lógica de negocio de usuarios.
type Service struct {
	db           *database.Pool
	repo         *Repository
	profiles     *userprofile.Repository
	verification *email.Verification
}

func NewService(db *database.Pool, repo *Repository, profiles *userprofile.Repository, verification *email.Verification) *Service {
	return &Service{
		db:           db,
		repo:         repo,
		profiles:     profiles,
		verification: verification,
	}
}

func (s *Service) FindAll(ctx context.Context) ([]User, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) FindByID(ctx context.Context, id string) (User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, dto CreateUserDTO) (User, error) {
	slog.Info("[registro] iniciando creación de usuario", "email", dto.Email)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	u, err := s.repo.CreateTx(ctx, tx, dto)
	if err != nil {
		slog.Error("[registro] error al insertar usuario", "email", dto.Email, "error", err)
		return User{}, err
	}
	slog.Info("[registro] usuario insertado en BD", "userId", u.ID, "email", u.Email)

	if err := s.profiles.CreateDefaultTx(ctx, tx, u.ID); err != nil {
		slog.Error("[registro] error al crear perfil", "userId", u.ID, "error", err)
		return User{}, err
	}
	slog.Info("[registro] perfil vacío creado", "userId", u.ID)

	if err := tx.Commit(ctx); err != nil {
		return User{}, fmt.Errorf("commit transaction: %w", err)
	}
	slog.Info("[registro] transacción confirmada", "userId", u.ID)

	authProvider := dto.AuthProvider
	if authProvider == "" {
		authProvider = "email"
	}

	if authProvider == "email" {
		slog.Info("[registro] enviando correo de verificación", "userId", u.ID, "email", u.Email)
		if _, err := s.verification.Send(ctx, u.ID, u.Email, u.FullName); err != nil {
			slog.Error("[registro] falló envío de correo", "userId", u.ID, "email", u.Email, "error", err)
			return User{}, fmt.Errorf("send verification email: %w", err)
		}
		slog.Info("[registro] correo de verificación enviado OK", "userId", u.ID, "email", u.Email)
		return u, nil
	}

	slog.Info("[registro] proveedor OAuth, marcando email verificado", "userId", u.ID, "provider", authProvider)
	verified, err := s.repo.MarkEmailVerified(ctx, u.ID)
	if err != nil {
		return User{}, err
	}
	return verified, nil
}

func (s *Service) Update(ctx context.Context, id string, dto UpdateUserDTO) (User, error) {
	return s.repo.Update(ctx, id, dto)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) VerifyEmail(ctx context.Context, token string) (User, error) {
	slog.Info("[verificación] validando token")
	data, err := s.verification.Consume(ctx, token)
	if err != nil {
		slog.Error("[verificación] token inválido o expirado", "error", err)
		return User{}, err
	}
	u, err := s.repo.MarkEmailVerified(ctx, data.UserID)
	if err != nil {
		return User{}, err
	}
	slog.Info("[verificación] email verificado OK", "userId", u.ID, "email", u.Email)
	return u, nil
}

func (s *Service) ResendVerification(ctx context.Context, emailAddr string) error {
	u, err := s.repo.FindByEmailForAuth(ctx, emailAddr)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if u.AuthProvider != "email" || u.EmailVerified {
		return nil
	}
	_, err = s.verification.Send(ctx, u.ID, u.Email, u.FullName)
	return err
}
