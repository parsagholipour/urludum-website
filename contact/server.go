package main

// The server-rendered contact page (GET/POST /contact/), served until the
// edge sends /contact/ to the React app; then this file and templates/ go.

import (
	"bytes"
	"context"
	"net/http"
	"time"
)

type pageData struct {
	Sent         bool
	Form         contactForm
	Errors       map[string]string
	Notice       string
	Question     string
	Token        string
	Topics       []string
	ContactEmail string
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	// Every page carries a one-time captcha question.
	h.Set("Cache-Control", "no-store")

	if r.URL.Path != "/contact/" {
		http.Redirect(w, r, "/contact/", http.StatusFound)
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		s.render(w, http.StatusOK, pageData{Sent: r.URL.Query().Get("sent") == "1"})
	case http.MethodPost:
		s.submit(w, r)
	default:
		h.Set("Allow", "GET, HEAD, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *server) render(w http.ResponseWriter, status int, d pageData) {
	d.Topics = topics
	d.ContactEmail = s.contactEmail
	if !d.Sent {
		d.Question, d.Token = s.captcha.issue(s.now())
	}
	var buf bytes.Buffer
	if err := s.tmpl.Execute(&buf, d); err != nil {
		s.log.Error("render", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func (s *server) submit(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	ip := clientIP(r)
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		s.render(w, http.StatusBadRequest, pageData{Notice: "We couldn't read that submission. Please try again."})
		return
	}
	f := contactForm{
		Name:    singleLine(r.PostForm.Get("name")),
		Email:   singleLine(r.PostForm.Get("email")),
		Company: singleLine(r.PostForm.Get("company")),
		Topic:   singleLine(r.PostForm.Get("topic")),
		Message: multiLine(r.PostForm.Get("message")),
	}

	if !s.limiter.allow(ip, now) {
		s.log.Warn("rate limited", "ip", ip)
		s.render(w, http.StatusTooManyRequests, pageData{Form: f,
			Notice: "You've sent several messages in a short time. Please try again later, or email us at " + s.contactEmail + "."})
		return
	}

	// Honeypot: people never see this field, bots fill it. Look successful.
	if r.PostForm.Get("website") != "" {
		s.log.Info("honeypot", "ip", ip)
		http.Redirect(w, r, "/contact/?sent=1", http.StatusSeeOther)
		return
	}

	errs := f.validate()
	if err := s.captcha.check(r.PostForm.Get("token"), r.PostForm.Get("answer"), now); err != nil {
		s.log.Info("captcha failed", "reason", err.Error(), "ip", ip)
		errs["answer"] = captchaMessage(err)
	}
	if len(errs) > 0 {
		s.render(w, http.StatusUnprocessableEntity, pageData{Form: f, Errors: errs})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.mail.send(ctx, f.message(ip, now)); err != nil {
		s.log.Error("send failed", "error", err, "ip", ip)
		s.render(w, http.StatusBadGateway, pageData{Form: f,
			Notice: "We couldn't send your message just now. Please try again in a few minutes, or email us at " + s.contactEmail + "."})
		return
	}
	s.log.Info("message sent", "topic", f.Topic, "ip", ip)
	http.Redirect(w, r, "/contact/?sent=1", http.StatusSeeOther)
}
