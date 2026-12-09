package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Keep in sync with TOPICS in web/app/lib/site.ts.
var topics = []string{"Distribution", "Retail", "Partnership", "Artist collaboration", "Other"}

type contactForm struct {
	Name, Email, Company, Topic, Message string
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
