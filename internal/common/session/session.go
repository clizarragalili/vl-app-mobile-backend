package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"github.com/viajeslili/vlapp/internal/common/redis"
	"github.com/viajeslili/vlapp/internal/config"
)

var (
	ErrNotFound      = errors.New("session not found")
	ErrIdleTimeout   = errors.New("session expired due to inactivity")
	ErrMaxTTLExpired = errors.New("session expired")
	ErrRedisDisabled = errors.New("redis is required for sessions")
)

const (
	sessionKeyPrefix = "vlapp:session:"
	activeSetKey     = "vlapp:sessions:active"
)

// Data información de sesión almacenada en Redis.
type Data struct {
	UserID         string    `json:"userId"`
	Email          string    `json:"email"`
	FullName       string    `json:"fullName"`
	CreatedAt      time.Time `json:"createdAt"`
	LastActivityAt time.Time `json:"lastActivityAt"`
}

// Store gestiona sesiones en Redis con timeout por inactividad.
type Store struct {
	redis       *redis.Client
	idleTimeout time.Duration
	maxTTL      time.Duration
}

func NewStore(redisClient *redis.Client, cfg config.SessionConfig) *Store {
	return &Store{
		redis:       redisClient,
		idleTimeout: cfg.IdleTimeout,
		maxTTL:      cfg.MaxTTL,
	}
}

func (s *Store) Enabled() bool {
	return s != nil && s.redis != nil && s.redis.Enabled()
}

func (s *Store) sessionKey(token string) string {
	return sessionKeyPrefix + token
}

// Create registra una nueva sesión en Redis.
func (s *Store) Create(ctx context.Context, userID, email, fullName string) (string, Data, error) {
	if !s.Enabled() {
		return "", Data{}, ErrRedisDisabled
	}

	now := time.Now().UTC()
	token, err := newToken()
	if err != nil {
		return "", Data{}, fmt.Errorf("generate token: %w", err)
	}
	data := Data{
		UserID:         userID,
		Email:          email,
		FullName:       fullName,
		CreatedAt:      now,
		LastActivityAt: now,
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return "", Data{}, err
	}

	if err := s.redis.Set(ctx, s.sessionKey(token), string(payload), s.maxTTL); err != nil {
		return "", Data{}, fmt.Errorf("save session: %w", err)
	}
	if err := s.redis.SAdd(ctx, activeSetKey, token); err != nil {
		return "", Data{}, fmt.Errorf("index session: %w", err)
	}

	return token, data, nil
}

// Validate verifica la sesión, aplica timeout de inactividad y renueva actividad.
func (s *Store) Validate(ctx context.Context, token string) (Data, error) {
	if !s.Enabled() {
		return Data{}, ErrRedisDisabled
	}

	raw, err := s.redis.Get(ctx, s.sessionKey(token))
	if err != nil {
		return Data{}, ErrNotFound
	}

	var data Data
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return Data{}, fmt.Errorf("decode session: %w", err)
	}

	now := time.Now().UTC()

	if now.Sub(data.CreatedAt) > s.maxTTL {
		_ = s.Delete(ctx, token)
		return Data{}, ErrMaxTTLExpired
	}

	if now.Sub(data.LastActivityAt) > s.idleTimeout {
		_ = s.Delete(ctx, token)
		return Data{}, ErrIdleTimeout
	}

	data.LastActivityAt = now
	payload, err := json.Marshal(data)
	if err != nil {
		return Data{}, err
	}

	remaining := s.maxTTL - now.Sub(data.CreatedAt)
	if remaining <= 0 {
		_ = s.Delete(ctx, token)
		return Data{}, ErrMaxTTLExpired
	}

	if err := s.redis.Set(ctx, s.sessionKey(token), string(payload), remaining); err != nil {
		return Data{}, fmt.Errorf("refresh session: %w", err)
	}

	return data, nil
}

// Delete elimina una sesión.
func (s *Store) Delete(ctx context.Context, token string) error {
	if !s.Enabled() {
		return ErrRedisDisabled
	}
	_ = s.redis.SRem(ctx, activeSetKey, token)
	return s.redis.Delete(ctx, s.sessionKey(token))
}

// DeleteAll elimina todas las sesiones activas.
func (s *Store) DeleteAll(ctx context.Context) (int, error) {
	if !s.Enabled() {
		return 0, ErrRedisDisabled
	}

	tokens, err := s.redis.SMembers(ctx, activeSetKey)
	if err != nil {
		return 0, fmt.Errorf("list sessions: %w", err)
	}

	for _, token := range tokens {
		_ = s.redis.Delete(ctx, s.sessionKey(token))
	}
	_ = s.redis.Delete(ctx, activeSetKey)

	return len(tokens), nil
}

// CountActive retorna cuántas sesiones hay en el índice.
func (s *Store) CountActive(ctx context.Context) (int, error) {
	if !s.Enabled() {
		return 0, ErrRedisDisabled
	}
	tokens, err := s.redis.SMembers(ctx, activeSetKey)
	if err != nil {
		return 0, err
	}
	return len(tokens), nil
}

// IsIdleTimeout indica si la sesión superó el tiempo máximo de inactividad.
func IsIdleTimeout(lastActivity time.Time, idleTimeout time.Duration) bool {
	return time.Now().UTC().Sub(lastActivity) > idleTimeout
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
