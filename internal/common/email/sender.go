package email

import (
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"

	"github.com/viajeslili/vlapp/internal/config"
)

type mailSender interface {
	Enabled() bool
	Send(to, subject, body string) error
}

type Sender struct {
	cfg    config.EmailConfig
	active mailSender
}

func NewSender(cfg config.EmailConfig) *Sender {
	s := &Sender{cfg: cfg}
	switch cfg.Provider {
	case "microsoft":
		s.active = newMicrosoftSender(cfg)
	default:
		s.active = &smtpSender{cfg: cfg}
	}
	slog.Info("[email] sender inicializado",
		"provider", cfg.Provider,
		"enabled", cfg.Enabled,
		"from", cfg.FromEmail,
		"senderReady", s.active.Enabled(),
	)
	return s
}

func (s *Sender) Enabled() bool {
	return s != nil && s.active != nil && s.active.Enabled()
}

func (s *Sender) Send(to, subject, body string) error {
	if !s.Enabled() {
		return fmt.Errorf("email sender is disabled")
	}
	return s.active.Send(to, subject, body)
}

type smtpSender struct {
	cfg config.EmailConfig
}

func (s *smtpSender) Enabled() bool {
	return s != nil && s.cfg.Enabled && s.cfg.Host != "" && s.cfg.Username != "" && s.cfg.Password != ""
}

func (s *smtpSender) Send(to, subject, body string) error {
	if !s.Enabled() {
		return fmt.Errorf("smtp is disabled")
	}

	from := s.cfg.FromEmail
	if s.cfg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.FromEmail)
	}

	headers := strings.Join([]string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
	return smtp.SendMail(addr, auth, s.cfg.FromEmail, []string{to}, []byte(headers))
}
