package auth

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"github.com/viajeslili/vlapp/internal/common/session"
	"github.com/viajeslili/vlapp/internal/config"
	"github.com/viajeslili/vlapp/internal/modules/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserInactive       = errors.New("user account is inactive")
	ErrRedisRequired      = errors.New("sessions require redis to be enabled")
	ErrUnauthorizedAdmin  = errors.New("invalid admin api key")
	ErrEmailNotVerified   = errors.New("email not verified")
)

type Service struct {
	users    *user.Repository
	sessions *session.Store
	cfg      config.SessionConfig
}

func NewService(users *user.Repository, sessions *session.Store, cfg config.SessionConfig) *Service {
	return &Service{
		users:    users,
		sessions: sessions,
		cfg:      cfg,
	}
}

func (s *Service) Login(ctx context.Context, dto LoginDTO) (LoginResponse, error) {
	if !s.sessions.Enabled() {
		return LoginResponse{}, ErrRedisRequired
	}

	u, err := s.users.FindByEmailForAuth(ctx, dto.Email)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return LoginResponse{}, ErrInvalidCredentials
		}
		return LoginResponse{}, err
	}

	if !u.Active {
		return LoginResponse{}, ErrUserInactive
	}
	if u.PasswordHash == nil || *u.PasswordHash == "" {
		return LoginResponse{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*u.PasswordHash), []byte(dto.Password)); err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}
	if u.AuthProvider == "email" && !u.EmailVerified {
		return LoginResponse{}, ErrEmailNotVerified
	}

	token, data, err := s.sessions.Create(ctx, u.ID, u.Email, u.FullName)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("create session: %w", err)
	}

	_ = s.users.TouchLastAccess(ctx, u.ID)

	return LoginResponse{
		Token:     token,
		ExpiresAt: data.CreatedAt.Add(s.cfg.MaxTTL),
		User: UserInfo{
			ID:       u.ID,
			Email:    u.Email,
			FullName: u.FullName,
		},
	}, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if !s.sessions.Enabled() {
		return ErrRedisRequired
	}
	return s.sessions.Delete(ctx, token)
}

func (s *Service) Me(ctx context.Context, token string) (SessionResponse, error) {
	if !s.sessions.Enabled() {
		return SessionResponse{}, ErrRedisRequired
	}

	data, err := s.sessions.Validate(ctx, token)
	if err != nil {
		return SessionResponse{}, err
	}

	return SessionResponse{
		UserID:         data.UserID,
		Email:          data.Email,
		FullName:       data.FullName,
		LastActivityAt: data.LastActivityAt,
	}, nil
}

func (s *Service) RevokeAllSessions(ctx context.Context, adminKey string) (int, error) {
	if adminKey == "" || adminKey != s.cfg.AdminAPIKey {
		return 0, ErrUnauthorizedAdmin
	}
	if !s.sessions.Enabled() {
		return 0, ErrRedisRequired
	}
	return s.sessions.DeleteAll(ctx)
}
