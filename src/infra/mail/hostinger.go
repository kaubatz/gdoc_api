package mail

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// envio de e-mail (texto e, opcionalmente, HTML) pela API de e-mail da Hostinger
type HostingerMail struct {
	client      *http.Client
	sendURL     string
	token       string
	displayName string
}

func NewHostingerMail(token, mailboxId, displayName string) *HostingerMail {
	return &HostingerMail{
		client:      &http.Client{Timeout: 30 * time.Second},
		sendURL:     "https://api.mail.hostinger.com/api/v1/mailboxes/" + url.PathEscape(mailboxId) + "/send",
		token:       token,
		displayName: displayName,
	}
}

// html vazio envia só o texto
func (h *HostingerMail) Send(to, subject, text, html string) error {
	message := map[string]any{
		"to":          []string{to},
		"displayName": h.displayName,
		"subject":     subject,
		"text":        text,
	}
	if html != "" {
		message["html"] = html
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, h.sendURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+h.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("API de e-mail respondeu %d: %s", resp.StatusCode, detail)
	}

	return nil
}
