package mailer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const resendURL = "https://api.resend.com/emails"

type ResendMailer struct {
	apiKey string
	from   string
	url    string
	client *http.Client
}

// NewResendMailer crée un ResendMailer. from doit utiliser un domaine vérifié chez Resend
func NewResendMailer(apiKey, from string) ResendMailer {
	return ResendMailer{
		apiKey: apiKey,
		from:   from,
		url:    resendURL,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// resendEmail est le corps JSON attendu par Resend
type resendEmail struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text"`
}

// Send envoie l'email. Il renvoie une erreur si Resend est injoignable ou s'il ne répond pas par un statut 2xx
func (m ResendMailer) Send(to, subject, body string) error {
	payload, err := json.Marshal(resendEmail{From: m.from, To: []string{to}, Subject: subject, Text: body})
	if err != nil {
		return fmt.Errorf("resend : encodage de l'email : %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, m.url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("resend : création de la requête : %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("resend : envoi à %s : %w", to, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("resend : envoi à %s : statut %d : %s", to, resp.StatusCode, detail)
	}
	return nil
}