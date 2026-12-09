package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var topics = []string{"Distribution", "Retail", "Partnership", "Artist collaboration", "Other"}

type server struct {
	tmpl         *template.Template
	captcha      *captcha
	limiter      *limiter
	mail         mailer
	contactEmail string
	now          func() time.Time
	log          *slog.Logger
}

type contactForm struct {
	Name, Email, Company, Topic, Message string
}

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

func captchaMessage(err error) string {
	switch {
	case errors.Is(err, errCaptchaWrong):
		return "That's not the right answer. Please try this new question."
	case errors.Is(err, errCaptchaExpired):
		return "That question expired. Please answer this new one."
	default:
		return "Please answer this new question."
	}
}

func (f contactForm) validate() map[string]string {
	errs := map[string]string{}
	switch n := utf8.RuneCountInString(f.Name); {
	case n == 0:
		errs["name"] = "Please enter your name."
	case n > 100:
		errs["name"] = "Please keep your name under 100 characters."
	}
	if !validEmail(f.Email) {
		errs["email"] = "Please enter a valid email address."
	}
	if utf8.RuneCountInString(f.Company) > 150 {
		errs["company"] = "Please keep the company name under 150 characters."
	}
	if !contains(topics, f.Topic) {
		errs["topic"] = "Please choose a topic."
	}
	switch n := utf8.RuneCountInString(strings.TrimSpace(f.Message)); {
	case n == 0:
		errs["message"] = "Please write a message."
	case n < 10:
		errs["message"] = "Please write a little more (at least 10 characters)."
	case n > 5000:
		errs["message"] = "Please keep your message under 5,000 characters."
	}
	return errs
}

func (f contactForm) message(ip string, now time.Time) message {
	company := f.Company
	if company == "" {
		company = "-"
	}
	body := fmt.Sprintf("New message from the urludum.com contact form.\n\n"+
		"Name:    %s\nEmail:   %s\nCompany: %s\nTopic:   %s\n\n"+
		"Message:\n%s\n\n"+
		"--\nSent %s from %s. Reply to this email to answer %s directly.\n",
		f.Name, f.Email, company, f.Topic, strings.TrimSpace(f.Message),
		now.UTC().Format("2006-01-02 15:04 MST"), ip, f.Name)
	return message{
		ReplyTo:   f.Email,
		ReplyName: f.Name,
		Subject:   truncate(fmt.Sprintf("Urludum contact: %s from %s", f.Topic, f.Name), 150),
		Body:      body,
	}
}

func validEmail(s string) bool {
	if len(s) > 254 || strings.ContainsAny(s, " <>") {
		return false
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	return at > 0 && strings.Contains(s[at+1:], ".")
}

// clientIP is the viewer's address: the cluster's edge sets X-Real-IP from
// CloudFront's X-Forwarded-For, replacing anything the viewer sent.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// singleLine trims a one-line field and drops control characters (no header
// tricks through line breaks).
func singleLine(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s))
}

// multiLine keeps line breaks and tabs, normalizes CRLF and drops other
// control characters.
func multiLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
