package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var questionRE = regexp.MustCompile(`What is (\w+) (plus|minus) (\d+)\?`)

type apiHarness struct {
	t    *testing.T
	s    *server
	h    http.Handler
	mail *fakeMailer
	now  time.Time
}

func newAPIHarness(t *testing.T) *apiHarness {
	t.Helper()
	a := &apiHarness{t: t, mail: &fakeMailer{}, now: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	a.s = &server{
		captcha:      newCaptcha([]byte("test-key")),
		limiter:      newLimiter(5, 15*time.Minute),
		mail:         a.mail,
		contactEmail: "support@example.com",
		now:          func() time.Time { return a.now },
		log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	a.h = a.s.api()
	return a
}

func (a *apiHarness) do(method, target, contentType, body string) (*httptest.ResponseRecorder, apiReply) {
	a.t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	r.Header.Set("X-Real-IP", "203.0.113.7")
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	var reply apiReply
	if strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
			a.t.Fatalf("reply is not JSON: %v: %s", err, w.Body.String())
		}
	}
	return w, reply
}

// question fetches a question and works out its answer.
func (a *apiHarness) question() (token, answer string) {
	a.t.Helper()
	w, reply := a.do(http.MethodGet, "/api/contact/question", "", "")
	if w.Code != http.StatusOK || reply.Token == "" {
		a.t.Fatalf("question: %d %s", w.Code, w.Body.String())
	}
	return reply.Token, solve(a.t, reply.Question)
}

func solve(t *testing.T, q string) string {
	t.Helper()
	m := questionRE.FindStringSubmatch(q)
	if m == nil {
		t.Fatalf("unexpected question %q", q)
	}
	x, _ := parseAnswer(m[1])
	y, _ := strconv.Atoi(m[3])
	if m[2] == "plus" {
		return strconv.Itoa(x + y)
	}
	return strconv.Itoa(x - y)
}

func (a *apiHarness) submit(s submission) (*httptest.ResponseRecorder, apiReply) {
	a.t.Helper()
	b, _ := json.Marshal(s)
	return a.do(http.MethodPost, "/api/contact", "application/json", string(b))
}

func goodSubmission(token, answer string) submission {
	return submission{Name: "Ada Lovelace", Email: "ada@example.com", Company: "Analytical Engines", Topic: "Distribution",
		Message: "We'd like to stock your playmats.", Answer: answer, Token: token}
}

func TestAPIQuestion(t *testing.T) {
	a := newAPIHarness(t)
	w, reply := a.do(http.MethodGet, "/api/contact/question", "", "")
	if w.Code != http.StatusOK || !questionRE.MatchString(reply.Question) || reply.Token == "" {
		t.Fatalf("got %d %+v", w.Code, reply)
	}
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", w.Header())
	}
}

func TestAPISends(t *testing.T) {
	a := newAPIHarness(t)
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	w, reply := a.submit(goodSubmission(token, answer))
	if w.Code != http.StatusOK || !reply.OK {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if len(a.mail.sent) != 1 {
		t.Fatalf("sent %d", len(a.mail.sent))
	}
	m := a.mail.sent[0]
	if m.ReplyTo != "ada@example.com" || m.Subject != "Urludum contact: Distribution from Ada Lovelace" || !strings.Contains(m.Body, "stock your playmats") {
		t.Errorf("message %+v", m)
	}
}

func TestAPICaptchaRules(t *testing.T) {
	cases := []struct {
		name  string
		wait  time.Duration
		alter func(s *submission)
		want  string
	}{
		{"wrong answer", 10 * time.Second, func(s *submission) { n, _ := strconv.Atoi(s.Answer); s.Answer = strconv.Itoa(n + 1) }, "not the right answer"},
		{"too fast", time.Second, nil, "answer this new question"},
		{"expired", 3 * time.Hour, nil, "question expired"},
		{"forged token", 10 * time.Second, func(s *submission) { s.Token = s.Token[:len(s.Token)-2] + "xx" }, "answer this new question"},
		{"missing token", 10 * time.Second, func(s *submission) { s.Token = "" }, "answer this new question"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newAPIHarness(t)
			token, answer := a.question()
			sub := goodSubmission(token, answer)
			if c.alter != nil {
				c.alter(&sub)
			}
			a.now = a.now.Add(c.wait)
			w, reply := a.submit(sub)
			if w.Code != http.StatusUnprocessableEntity || !strings.Contains(reply.Errors["answer"], c.want) {
				t.Fatalf("got %d %+v", w.Code, reply)
			}
			if reply.Token == "" || reply.Token == token || reply.Question == "" {
				t.Errorf("no new question: %+v", reply)
			}
			if len(a.mail.sent) != 0 {
				t.Errorf("sent mail")
			}
		})
	}
}

func TestAPITokenWorksOnce(t *testing.T) {
	a := newAPIHarness(t)
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	if w, _ := a.submit(goodSubmission(token, answer)); w.Code != http.StatusOK {
		t.Fatalf("first: %d", w.Code)
	}
	if w, _ := a.submit(goodSubmission(token, answer)); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("replay: %d", w.Code)
	}
}

func TestAPIHoneypot(t *testing.T) {
	a := newAPIHarness(t)
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	sub := goodSubmission(token, answer)
	sub.Website = "http://spam.example"
	if w, reply := a.submit(sub); w.Code != http.StatusOK || !reply.OK || len(a.mail.sent) != 0 {
		t.Fatalf("got %d %+v, sent %d", w.Code, reply, len(a.mail.sent))
	}
}

func TestAPIValidation(t *testing.T) {
	a := newAPIHarness(t)
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	sub := goodSubmission(token, answer)
	sub.Name, sub.Email, sub.Topic, sub.Message = "", "not-an-email", "Free money", "hi"
	w, reply := a.submit(sub)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", w.Code)
	}
	for field, want := range map[string]string{"name": "enter your name", "email": "valid email", "topic": "choose a topic", "message": "at least 10"} {
		if !strings.Contains(reply.Errors[field], want) {
			t.Errorf("%s: %q", field, reply.Errors[field])
		}
	}
	if _, ok := reply.Errors["answer"]; ok {
		t.Errorf("the right answer was refused: %+v", reply.Errors)
	}
}

func TestAPIRateLimit(t *testing.T) {
	a := newAPIHarness(t)
	for i := 1; i <= 6; i++ {
		token, answer := a.question()
		a.now = a.now.Add(10 * time.Second)
		w, reply := a.submit(goodSubmission(token, answer))
		if i <= 5 && w.Code != http.StatusOK {
			t.Fatalf("submission %d: %d", i, w.Code)
		}
		if i == 6 && (w.Code != http.StatusTooManyRequests || !strings.Contains(reply.Error, "support@example.com") || reply.Token == "") {
			t.Fatalf("sixth: %d %+v", w.Code, reply)
		}
	}
}

func TestAPISendFailure(t *testing.T) {
	a := newAPIHarness(t)
	a.mail.err = errors.New("sendgrid down")
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	w, reply := a.submit(goodSubmission(token, answer))
	if w.Code != http.StatusBadGateway || !strings.Contains(reply.Error, "send your message just now") || reply.Token == "" {
		t.Fatalf("got %d %+v", w.Code, reply)
	}
}

func TestAPIRejectsNonJSON(t *testing.T) {
	a := newAPIHarness(t)
	token, answer := a.question()
	a.now = a.now.Add(10 * time.Second)
	form := "name=Ada&email=ada%40example.com&topic=Retail&message=hello+there+friends&token=" + token + "&answer=" + answer
	if w, _ := a.do(http.MethodPost, "/api/contact", "application/x-www-form-urlencoded", form); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("form post: %d", w.Code)
	}
	if w, _ := a.do(http.MethodPost, "/api/contact", "application/json", "{not json"); w.Code != http.StatusBadRequest {
		t.Errorf("bad json: %d", w.Code)
	}
	if len(a.mail.sent) != 0 {
		t.Errorf("sent mail")
	}
}

func TestAPIRoutes(t *testing.T) {
	a := newAPIHarness(t)
	if w, _ := a.do(http.MethodGet, "/api/nope", "", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown path: %d", w.Code)
	}
	if w, _ := a.do(http.MethodPut, "/api/contact", "application/json", "{}"); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("PUT: %d", w.Code)
	}
}
