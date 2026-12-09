package main

import (
	"crypto/hmac"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A captcha question is a small sum with the first number in words ("What is
// seven plus 4?"). Instead of server-side state the form carries a token: the
// time it was issued, a nonce and an HMAC over both and the answer. A token is
// good once, no sooner than minAge after it was issued (people need a moment to
// fill in the form) and no later than maxAge.
type captcha struct {
	key    []byte
	minAge time.Duration
	maxAge time.Duration

	mu   sync.Mutex
	used map[string]time.Time // nonce -> when it can be forgotten
}

var (
	errCaptchaWrong   = errors.New("wrong answer")
	errCaptchaExpired = errors.New("question expired")
	errCaptchaTooFast = errors.New("answered too fast")
	errCaptchaUsed    = errors.New("question already used")
	errCaptchaInvalid = errors.New("invalid token")
)

var numberWords = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}

// maxAnswer bounds the answers issue can produce (9 plus 9).
const maxAnswer = 18

func newCaptcha(key []byte) *captcha {
	return &captcha{key: key, minAge: 3 * time.Second, maxAge: 2 * time.Hour, used: map[string]time.Time{}}
}

func (c *captcha) issue(now time.Time) (question, token string) {
	a := 2 + rand.IntN(8) // 2..9
	b := 1 + rand.IntN(9) // 1..9
	answer := a + b
	question = fmt.Sprintf("What is %s plus %d?", numberWords[a], b)
	if a > b && rand.IntN(3) == 0 {
		answer = a - b
		question = fmt.Sprintf("What is %s minus %d?", numberWords[a], b)
	}
	nonce := make([]byte, 12)
	_, _ = crand.Read(nonce)
	issued := strconv.FormatInt(now.Unix(), 10)
	n := base64.RawURLEncoding.EncodeToString(nonce)
	return question, issued + "." + n + "." + c.sign(issued, n, answer)
}

func (c *captcha) sign(issued, nonce string, answer int) string {
	m := hmac.New(sha256.New, c.key)
	fmt.Fprintf(m, "%s.%s.%d", issued, nonce, answer)
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// check uses up the token whatever the answer, so every attempt needs a new
// question; a forged token (one no answer signs) is refused without being kept.
func (c *captcha) check(token, answer string, now time.Time) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errCaptchaInvalid
	}
	sec, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return errCaptchaInvalid
	}
	expected := -1
	for n := 0; n <= maxAnswer; n++ {
		if hmac.Equal([]byte(c.sign(parts[0], parts[1], n)), []byte(parts[2])) {
			expected = n
			break
		}
	}
	if expected < 0 {
		return errCaptchaInvalid
	}
	issued := time.Unix(sec, 0)
	if now.Sub(issued) > c.maxAge {
		return errCaptchaExpired
	}

	c.mu.Lock()
	for nonce, until := range c.used {
		if now.After(until) {
			delete(c.used, nonce)
		}
	}
	_, seen := c.used[parts[1]]
	c.used[parts[1]] = issued.Add(c.maxAge)
	c.mu.Unlock()

	switch {
	case seen:
		return errCaptchaUsed
	case now.Sub(issued) < c.minAge:
		return errCaptchaTooFast
	}
	if got, ok := parseAnswer(answer); !ok || got != expected {
		return errCaptchaWrong
	}
	return nil
}

// parseAnswer accepts digits or a number word ("11", "eleven").
func parseAnswer(s string) (int, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	for n, w := range numberWords {
		if s == w {
			return n, true
		}
	}
	return 0, false
}
