// urludum-contact is the contact form API of urludum.com: it hands out captcha
// questions and emails valid submissions through SendGrid. The site itself is
// a static React app (web/, served by Caddy); the cluster's edge sends /api/*
// here.
package main

import (
	"context"
	crand "crypto/rand"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type config struct {
	addr         string
	template     string
	sendgridURL  string
	sendgridKey  string
	mailFrom     string
	mailFromName string
	mailTo       string
	contactEmail string // shown on the page
}

func configFromEnv(getenv func(string) string) (config, error) {
	get := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}
	c := config{
		addr:         get("LISTEN_ADDR", ":8080"),
		template:     get("TEMPLATE", "/templates/contact.html"),
		sendgridURL:  get("SENDGRID_URL", "https://api.sendgrid.com/v3/mail/send"),
		sendgridKey:  getenv("SENDGRID_API_KEY"),
		mailFrom:     getenv("MAIL_FROM"),
		mailFromName: get("MAIL_FROM_NAME", "Urludum website"),
		mailTo:       getenv("MAIL_TO"),
	}
	c.contactEmail = get("CONTACT_EMAIL", c.mailTo)
	for name, v := range map[string]string{"SENDGRID_API_KEY": c.sendgridKey, "MAIL_FROM": c.mailFrom, "MAIL_TO": c.mailTo} {
		if v == "" {
			return c, errors.New(name + " is required")
		}
	}
	return c, nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := configFromEnv(os.Getenv)
	if err != nil {
		log.Error("config", "error", err)
		os.Exit(1)
	}
	tmpl, err := template.ParseFiles(cfg.template)
	if err != nil {
		log.Error("template", "error", err)
		os.Exit(1)
	}

	// Captcha tokens are signed with a key that lives only in this process: a
	// restart just means a form loaded before it asks a new question.
	key := make([]byte, 32)
	if _, err := crand.Read(key); err != nil {
		log.Error("captcha key", "error", err)
		os.Exit(1)
	}

	s := &server{
		tmpl:         tmpl,
		captcha:      newCaptcha(key),
		limiter:      newLimiter(5, 15*time.Minute),
		mail:         &sendgrid{url: cfg.sendgridURL, key: cfg.sendgridKey, from: cfg.mailFrom, fromName: cfg.mailFromName, to: cfg.mailTo, client: &http.Client{Timeout: 15 * time.Second}},
		contactEmail: cfg.contactEmail,
		now:          time.Now,
		log:          log,
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", s.api())
	mux.Handle("/contact/", s) // legacy page, until the edge sends /contact/ to the React app
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	log.Info("listening", "addr", cfg.addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("serve", "error", err)
		os.Exit(1)
	}
}
