package main

import (
	"context"
	"encoding/json"
	"html/template"
	"log/slog"
	"mime"
	"net/http"
	"time"
)

type server struct {
	tmpl         *template.Template // the legacy server-rendered page (server.go)
	captcha      *captcha
	limiter      *limiter
	mail         mailer
	contactEmail string
	now          func() time.Time
	log          *slog.Logger
}

// The JSON API the contact page (web/) calls:
//
//	GET  /api/contact/question  -> {question, token}
//	POST /api/contact           <- {name, email, company, topic, message, answer, token, website}
//	                            -> 200 {ok} | 4xx/5xx {error?, errors?, question, token}
//
// Every failure carries a new question, since a question works once. Requests
// must be JSON, so another site can't post here without a CORS preflight,
// which this API never allows.
func (s *server) api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/contact/question", s.apiQuestion)
	mux.HandleFunc("POST /api/contact", s.apiSubmit)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		mux.ServeHTTP(w, r)
	})
}

type submission struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Company string `json:"company"`
	Topic   string `json:"topic"`
	Message string `json:"message"`
	Answer  string `json:"answer"`
	Token   string `json:"token"`
	Website string `json:"website"` // honeypot
}

type apiReply struct {
	OK       bool              `json:"ok,omitempty"`
	Error    string            `json:"error,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
	Question string            `json:"question,omitempty"`
	Token    string            `json:"token,omitempty"`
}

func (s *server) apiQuestion(w http.ResponseWriter, _ *http.Request) {
	var reply apiReply
	reply.Question, reply.Token = s.captcha.issue(s.now())
	writeJSON(w, http.StatusOK, reply)
}

// fail answers with an error and a new question.
func (s *server) fail(w http.ResponseWriter, status int, reply apiReply) {
	reply.Question, reply.Token = s.captcha.issue(s.now())
	writeJSON(w, status, reply)
}

func (s *server) apiSubmit(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	ip := clientIP(r)
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		s.fail(w, http.StatusUnsupportedMediaType, apiReply{Error: "Please send the form as JSON."})
		return
	}
	var in submission
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		s.fail(w, http.StatusBadRequest, apiReply{Error: "We couldn't read that submission. Please try again."})
		return
	}
	if !s.limiter.allow(ip, now) {
		s.log.Warn("rate limited", "ip", ip)
		s.fail(w, http.StatusTooManyRequests, apiReply{
			Error: "You've sent several messages in a short time. Please try again later, or email us at " + s.contactEmail + "."})
		return
	}
	// Honeypot: people never see this field, bots fill it. Look successful.
	if in.Website != "" {
		s.log.Info("honeypot", "ip", ip)
		writeJSON(w, http.StatusOK, apiReply{OK: true})
		return
	}

	f := contactForm{
		Name:    singleLine(in.Name),
		Email:   singleLine(in.Email),
		Company: singleLine(in.Company),
		Topic:   singleLine(in.Topic),
		Message: multiLine(in.Message),
	}
	errs := f.validate()
	if err := s.captcha.check(in.Token, in.Answer, now); err != nil {
		s.log.Info("captcha failed", "reason", err.Error(), "ip", ip)
		errs["answer"] = captchaMessage(err)
	}
	if len(errs) > 0 {
		s.fail(w, http.StatusUnprocessableEntity, apiReply{Errors: errs})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := s.mail.send(ctx, f.message(ip, now)); err != nil {
		s.log.Error("send failed", "error", err, "ip", ip)
		s.fail(w, http.StatusBadGateway, apiReply{
			Error: "We couldn't send your message just now. Please try again in a few minutes, or email us at " + s.contactEmail + "."})
		return
	}
	s.log.Info("message sent", "topic", f.Topic, "ip", ip)
	writeJSON(w, http.StatusOK, apiReply{OK: true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
