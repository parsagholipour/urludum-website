package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendgridRequest(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key-123" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &got); err != nil {
			t.Errorf("json: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	s := &sendgrid{url: srv.URL, key: "key-123", from: "from@example.com", fromName: "Urludum website", to: "to@example.com", client: srv.Client()}
	err := s.send(context.Background(), message{ReplyTo: "ada@example.com", ReplyName: "Ada", Subject: "Hi", Body: "Hello"})
	if err != nil {
		t.Fatal(err)
	}
	enc, _ := json.Marshal(got)
	for _, want := range []string{`"reply_to":{"email":"ada@example.com","name":"Ada"}`, `"to":[{"email":"to@example.com"}]`,
		`"from":{"email":"from@example.com","name":"Urludum website"}`, `"click_tracking":{"enable":false,"enable_text":false}`, `"value":"Hello"`} {
		if !strings.Contains(string(enc), want) {
			t.Errorf("payload lacks %s:\n%s", want, enc)
		}
	}
}

func TestSendgridError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"errors":[{"message":"bad key"}]}`, http.StatusUnauthorized)
	}))
	defer srv.Close()
	s := &sendgrid{url: srv.URL, key: "k", from: "f@example.com", to: "t@example.com", client: srv.Client()}
	err := s.send(context.Background(), message{ReplyTo: "a@example.com", Subject: "s", Body: "b"})
	if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("err = %v", err)
	}
}

func TestConfigRequiresSecrets(t *testing.T) {
	env := map[string]string{"MAIL_FROM": "f@example.com", "MAIL_TO": "t@example.com"}
	if _, err := configFromEnv(func(k string) string { return env[k] }); err == nil || !strings.Contains(err.Error(), "SENDGRID_API_KEY") {
		t.Fatalf("err = %v", err)
	}
	env["SENDGRID_API_KEY"] = "k"
	c, err := configFromEnv(func(k string) string { return env[k] })
	if err != nil || c.contactEmail != "t@example.com" || c.addr != ":8080" {
		t.Fatalf("config %+v, %v", c, err)
	}
}
