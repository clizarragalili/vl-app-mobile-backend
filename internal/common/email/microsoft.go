package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/viajeslili/vlapp/internal/config"
)

type microsoftSender struct {
	cfg        config.EmailConfig
	httpClient *http.Client
	token      string
	tokenExp   time.Time
	mu         sync.Mutex
}

func newMicrosoftSender(cfg config.EmailConfig) *microsoftSender {
	return &microsoftSender{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (m *microsoftSender) Enabled() bool {
	return m != nil &&
		m.cfg.Enabled &&
		m.cfg.MicrosoftTenantID != "" &&
		m.cfg.MicrosoftClientID != "" &&
		m.cfg.MicrosoftClientSecret != "" &&
		m.cfg.FromEmail != ""
}

func (m *microsoftSender) Send(to, subject, body string) error {
	if !m.Enabled() {
		return fmt.Errorf("microsoft email is not configured")
	}

	slog.Info("[microsoft] obteniendo token de acceso...")
	token, err := m.accessToken()
	if err != nil {
		slog.Error("[microsoft] error al obtener token", "error", err)
		return fmt.Errorf("microsoft access token: %w", err)
	}
	slog.Info("[microsoft] token obtenido OK")

	slog.Info("[microsoft] enviando correo",
		"from", m.cfg.FromEmail,
		"to", to,
		"subject", subject,
	)

	payload := map[string]any{
		"message": map[string]any{
			"subject": subject,
			"body": map[string]string{
				"contentType": "HTML",
				"content":     body,
			},
			"from": map[string]any{
				"emailAddress": map[string]string{
					"address": m.cfg.FromEmail,
					"name":    m.cfg.FromName,
				},
			},
			"toRecipients": []map[string]any{
				{
					"emailAddress": map[string]string{
						"address": to,
					},
				},
			},
		},
		"saveToSentItems": true,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf(
		"https://graph.microsoft.com/v1.0/users/%s/sendMail",
		url.PathEscape(m.cfg.FromEmail),
	)
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("microsoft send mail: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		slog.Error("[microsoft] Graph API rechazó el envío", "status", resp.StatusCode, "body", strings.TrimSpace(string(respBody)))
		return fmt.Errorf("microsoft send mail status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	slog.Info("[microsoft] correo enviado OK", "to", to)
	return nil
}

func (m *microsoftSender) accessToken() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.token != "" && time.Now().Before(m.tokenExp.Add(-1*time.Minute)) {
		return m.token, nil
	}

	form := url.Values{
		"client_id":     {m.cfg.MicrosoftClientID},
		"client_secret": {m.cfg.MicrosoftClientSecret},
		"scope":         {"https://graph.microsoft.com/.default"},
		"grant_type":    {"client_credentials"},
	}

	tokenURL := fmt.Sprintf(
		"https://login.microsoftonline.com/%s/oauth2/v2.0/token",
		m.cfg.MicrosoftTenantID,
	)
	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("token status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var parsed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", err
	}
	if parsed.AccessToken == "" {
		if parsed.Description != "" {
			return "", fmt.Errorf("%s: %s", parsed.Error, parsed.Description)
		}
		return "", fmt.Errorf("empty access token")
	}

	m.token = parsed.AccessToken
	expiresIn := parsed.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	m.tokenExp = time.Now().Add(time.Duration(expiresIn) * time.Second)
	return m.token, nil
}
