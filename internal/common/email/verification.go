package email

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/viajeslili/vlapp/internal/common/redis"
	"github.com/viajeslili/vlapp/internal/config"
)

var (
	ErrVerificationNotFound = errors.New("verification token not found or expired")
	ErrRedisRequired        = errors.New("redis is required for email verification")
)

const verificationKeyPrefix = "vlapp:email-verify:"

type verificationData struct {
	UserID   string `json:"userId"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
}

type Verification struct {
	redis  *redis.Client
	sender *Sender
	cfg    config.EmailConfig
}

func NewVerification(redisClient *redis.Client, sender *Sender, cfg config.EmailConfig) *Verification {
	return &Verification{
		redis:  redisClient,
		sender: sender,
		cfg:    cfg,
	}
}

func (v *Verification) Enabled() bool {
	return v != nil && v.redis != nil && v.redis.Enabled()
}

func (v *Verification) Send(ctx context.Context, userID, email, fullName string) (string, error) {
	if !v.Enabled() {
		return "", ErrRedisRequired
	}

	token, err := newToken()
	if err != nil {
		return "", fmt.Errorf("generate verification token: %w", err)
	}

	payload, err := json.Marshal(verificationData{
		UserID:   userID,
		Email:    email,
		FullName: fullName,
	})
	if err != nil {
		return "", err
	}

	if err := v.redis.Set(ctx, verificationKeyPrefix+token, string(payload), v.cfg.VerifyTTL); err != nil {
		return "", fmt.Errorf("store verification token: %w", err)
	}

	verifyURL := fmt.Sprintf("%s/users/verify-email?token=%s", strings.TrimRight(v.cfg.PublicURL, "/"), token)
	subject := "Confirma tu correo - Viajes Lili"
	body := fmt.Sprintf(`<p>Hola %s,</p>
<p>Gracias por registrarte en Viajes Lili. Confirma tu correo haciendo clic en el siguiente enlace:</p>
<p><a href="%s">Verificar mi correo</a></p>
<p>Este enlace expira en %s.</p>
<p>Si no creaste esta cuenta, ignora este mensaje.</p>`, fullName, verifyURL, v.cfg.VerifyTTL)

	slog.Info("[email] token guardado en Redis",
		"userId", userID,
		"to", email,
		"provider", v.cfg.Provider,
		"senderEnabled", v.sender.Enabled(),
		"verifyURL", verifyURL,
	)

	if v.sender.Enabled() {
		slog.Info("[email] enviando correo...", "to", email, "from", v.cfg.FromEmail)
		if err := v.sender.Send(email, subject, body); err != nil {
			slog.Error("[email] error al enviar", "to", email, "error", err)
			_ = v.redis.Delete(ctx, verificationKeyPrefix+token)
			return "", fmt.Errorf("send verification email: %w", err)
		}
		slog.Info("[email] correo enviado correctamente", "to", email)
	} else {
		slog.Warn("email deshabilitado, enlace de verificación generado",
			"email", email,
			"verifyURL", verifyURL,
		)
	}

	return token, nil
}

func (v *Verification) Consume(ctx context.Context, token string) (verificationData, error) {
	if !v.Enabled() {
		return verificationData{}, ErrRedisRequired
	}

	raw, err := v.redis.Get(ctx, verificationKeyPrefix+token)
	if err != nil {
		return verificationData{}, ErrVerificationNotFound
	}

	var data verificationData
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return verificationData{}, fmt.Errorf("decode verification token: %w", err)
	}

	_ = v.redis.Delete(ctx, verificationKeyPrefix+token)
	return data, nil
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
