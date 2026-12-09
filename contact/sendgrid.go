package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type message struct {
	ReplyTo   string
	ReplyName string
	Subject   string
	Body      string
}

type mailer interface {
	send(ctx context.Context, m message) error
}

// sendgrid sends through SendGrid's v3 Mail Send API.
type sendgrid struct {
	url, key       string
	from, fromName string
	to             string
	client         *http.Client
}

type sgAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

func (s *sendgrid) send(ctx context.Context, m message) error {
	payload := map[string]any{
		"personalizations": []any{map[string]any{"to": []sgAddress{{Email: s.to}}}},
		"from":             sgAddress{Email: s.from, Name: s.fromName},
		"reply_to":         sgAddress{Email: m.ReplyTo, Name: m.ReplyName},
		"subject":          m.Subject,
		"content":          []any{map[string]string{"type": "text/plain", "value": m.Body}},
		// A plain message: no rewritten links, no tracking pixel.
		"tracking_settings": map[string]any{
			"click_tracking": map[string]bool{"enable": false, "enable_text": false},
			"open_tracking":  map[string]bool{"enable": false},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("sendgrid: %s: %s", resp.Status, bytes.TrimSpace(detail))
	}
	return nil
}
