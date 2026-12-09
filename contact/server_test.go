package main

import (
	"context"
	"errors"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

type fakeMailer struct {
	sent []message
	err  error
}

func (f *fakeMailer) send(_ context.Context, m message) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}

type harness struct {
	t    *testing.T
	s    *server
	mail *fakeMailer
	now  time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	tmpl := template.Must(template.ParseFiles("templates/contact.html"))
	h := &harness{t: t, mail: &fakeMailer{}, now: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	h.s = &server{
		tmpl:         tmpl,
		captcha:      newCaptcha([]byte("test-key")),
		limiter:      newLimiter(5, 15*time.Minute),
		mail:         h.mail,
		contactEmail: "support@example.com",
		now:          func() time.Time { return h.now },
		log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return h
}

func (h *harness) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	r := httptest.NewRequest(method, target, body)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	r.Header.Set("X-Real-IP", "203.0.113.7")
	w := httptest.NewRecorder()
	h.s.ServeHTTP(w, r)
	return w
}

var (
	questionRE = regexp.MustCompile(`What is (\w+) (plus|minus) (\d+)\?`)
	tokenRE    = regexp.MustCompile(`name="token" value="([^"]+)"`)
)

// load GETs the page and returns its token and the right answer.
func (h *harness) load() (token, answer string) {
	h.t.Helper()
	w := h.do(http.MethodGet, "/contact/", nil)
	return h.question(w.Body.String())
}

func (h *harness) question(page string) (token, answer string) {
	h.t.Helper()
	q := questionRE.FindStringSubmatch(page)
	tk := tokenRE.FindStringSubmatch(page)
	if q == nil || tk == nil {
		h.t.Fatalf("no question or token in page")
	}
	a, _ := parseAnswer(q[1])
	b, _ := strconv.Atoi(q[3])
	if q[2] == "plus" {
		return tk[1], strconv.Itoa(a + b)
	}
	return tk[1], strconv.Itoa(a - b)
}

func validForm(token, answer string) url.Values {
	return url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.com"}, "company": {"Analytical Engines"},
		"topic": {"Distribution"}, "message": {"We'd like to stock your playmats."},
		"token": {token}, "answer": {answer}, "website": {""},
	}
}

func TestPageRenders(t *testing.T) {
	h := newHarness(t)
	w := h.do(http.MethodGet, "/contact/", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "form-action 'self'") {
		t.Errorf("CSP: %q", w.Header().Get("Content-Security-Policy"))
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control: %q", w.Header().Get("Cache-Control"))
	}
	body := w.Body.String()
	for _, want := range []string{`<form method="post" action="/contact/">`, "Quick check", "mailto:support@example.com", "<option>Artist collaboration</option>"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	h.question(body)
}

func TestSendsMessage(t *testing.T) {
	h := newHarness(t)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	w := h.do(http.MethodPost, "/contact/", validForm(token, answer))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/contact/?sent=1" {
		t.Fatalf("got %d %q, want 303 to /contact/?sent=1; body: %s", w.Code, w.Header().Get("Location"), w.Body.String())
	}
	if len(h.mail.sent) != 1 {
		t.Fatalf("sent %d messages", len(h.mail.sent))
	}
	m := h.mail.sent[0]
	if m.ReplyTo != "ada@example.com" || m.ReplyName != "Ada Lovelace" {
		t.Errorf("reply-to %q %q", m.ReplyTo, m.ReplyName)
	}
	if m.Subject != "Urludum contact: Distribution from Ada Lovelace" {
		t.Errorf("subject %q", m.Subject)
	}
	for _, want := range []string{"Analytical Engines", "We'd like to stock your playmats.", "203.0.113.7"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body lacks %q:\n%s", want, m.Body)
		}
	}

	done := h.do(http.MethodGet, "/contact/?sent=1", nil)
	if !strings.Contains(done.Body.String(), "your message is on its way") || strings.Contains(done.Body.String(), "<form") {
		t.Errorf("success page wrong")
	}
}

func TestCaptchaRules(t *testing.T) {
	cases := []struct {
		name  string
		wait  time.Duration
		alter func(token, answer string) (string, string)
		want  string
	}{
		{"wrong answer", 10 * time.Second, func(tk, a string) (string, string) { n, _ := strconv.Atoi(a); return tk, strconv.Itoa(n + 1) }, "not the right answer"},
		{"too fast", time.Second, nil, "answer this new question"},
		{"expired", 3 * time.Hour, nil, "question expired"},
		{"forged token", 10 * time.Second, func(tk, a string) (string, string) { return tk[:len(tk)-2] + "xx", a }, "answer this new question"},
		{"missing token", 10 * time.Second, func(_, a string) (string, string) { return "", a }, "answer this new question"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			token, answer := h.load()
			if c.alter != nil {
				token, answer = c.alter(token, answer)
			}
			h.now = h.now.Add(c.wait)
			w := h.do(http.MethodPost, "/contact/", validForm(token, answer))
			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status %d", w.Code)
			}
			if !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("page lacks %q", c.want)
			}
			if len(h.mail.sent) != 0 {
				t.Errorf("sent mail")
			}
			// The form keeps what was typed and asks a new question.
			if !strings.Contains(w.Body.String(), `value="Ada Lovelace"`) {
				t.Errorf("name not kept")
			}
			if newToken, _ := h.question(w.Body.String()); newToken == token {
				t.Errorf("same token reissued")
			}
		})
	}
}

func TestTokenWorksOnce(t *testing.T) {
	h := newHarness(t)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	if w := h.do(http.MethodPost, "/contact/", validForm(token, answer)); w.Code != http.StatusSeeOther {
		t.Fatalf("first: %d", w.Code)
	}
	if w := h.do(http.MethodPost, "/contact/", validForm(token, answer)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("replay: %d", w.Code)
	}
	if len(h.mail.sent) != 1 {
		t.Errorf("sent %d", len(h.mail.sent))
	}
}

func TestWrongAnswerUsesUpToken(t *testing.T) {
	h := newHarness(t)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	n, _ := strconv.Atoi(answer)
	h.do(http.MethodPost, "/contact/", validForm(token, strconv.Itoa(n+1)))
	if w := h.do(http.MethodPost, "/contact/", validForm(token, answer)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("second try on the same question: %d", w.Code)
	}
}

func TestHoneypot(t *testing.T) {
	h := newHarness(t)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	f := validForm(token, answer)
	f.Set("website", "http://spam.example")
	w := h.do(http.MethodPost, "/contact/", f)
	if w.Code != http.StatusSeeOther || len(h.mail.sent) != 0 {
		t.Fatalf("status %d, sent %d", w.Code, len(h.mail.sent))
	}
}

func TestValidation(t *testing.T) {
	h := newHarness(t)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	f := validForm(token, answer)
	f.Set("name", `<script>alert(1)</script>`)
	f.Set("email", "not-an-email")
	f.Set("topic", "Free money")
	f.Set("message", "hi")
	w := h.do(http.MethodPost, "/contact/", f)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"valid email address", "choose a topic", "at least 10 characters", "&lt;script&gt;alert(1)&lt;/script&gt;", `aria-invalid="true"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)") {
		t.Errorf("name not escaped")
	}
	if len(h.mail.sent) != 0 {
		t.Errorf("sent mail")
	}
}

func TestRateLimit(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < 6; i++ {
		token, answer := h.load()
		h.now = h.now.Add(10 * time.Second)
		w := h.do(http.MethodPost, "/contact/", validForm(token, answer))
		if i < 5 && w.Code != http.StatusSeeOther {
			t.Fatalf("submission %d: %d", i+1, w.Code)
		}
		if i == 5 && w.Code != http.StatusTooManyRequests {
			t.Fatalf("sixth submission: %d", w.Code)
		}
	}
	h.now = h.now.Add(16 * time.Minute)
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	if w := h.do(http.MethodPost, "/contact/", validForm(token, answer)); w.Code != http.StatusSeeOther {
		t.Fatalf("after the window: %d", w.Code)
	}
}

func TestSendFailure(t *testing.T) {
	h := newHarness(t)
	h.mail.err = errors.New("sendgrid down")
	token, answer := h.load()
	h.now = h.now.Add(10 * time.Second)
	w := h.do(http.MethodPost, "/contact/", validForm(token, answer))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "send your message just now") || !strings.Contains(body, "stock your playmats") {
		t.Errorf("failure page should explain and keep the message")
	}
}

func TestOtherPathsAndMethods(t *testing.T) {
	h := newHarness(t)
	if w := h.do(http.MethodGet, "/contact/anything", nil); w.Code != http.StatusFound || w.Header().Get("Location") != "/contact/" {
		t.Errorf("subpath: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := h.do(http.MethodPut, "/contact/", nil); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("PUT: %d", w.Code)
	}
}

func TestParseAnswer(t *testing.T) {
	for in, want := range map[string]int{"11": 11, " 7 ": 7, "Eleven": 11, "three": 3} {
		if got, ok := parseAnswer(in); !ok || got != want {
			t.Errorf("parseAnswer(%q) = %d, %v", in, got, ok)
		}
	}
	if _, ok := parseAnswer("lots"); ok {
		t.Errorf("parseAnswer(lots) ok")
	}
}

func TestValidEmail(t *testing.T) {
	for in, want := range map[string]bool{
		"a@example.com": true, "first.last+tag@sub.example.co": true,
		"no-at.example.com": false, "a@localhost": false, "Ada <a@example.com>": false, "a@example.com\nBcc: x@y.z": false, "": false,
	} {
		if got := validEmail(singleLine(in)); got != want {
			t.Errorf("validEmail(%q) = %v", in, got)
		}
	}
}
