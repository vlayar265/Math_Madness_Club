// Package auth: a tiny signed-cookie session for the admin area,
// CSRF tokens and an in-memory rate limiter. Standard library only.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	cookieName = "mm_admin"
	sessionTTL = 12 * time.Hour
)

type Auth struct {
	secret   []byte
	password string
	secure   bool
}

func New(password, secret string, secure bool) *Auth {
	key := []byte(secret)
	if len(key) == 0 {
		// No secret configured: random key, sessions reset on every restart.
		key = make([]byte, 32)
		_, _ = rand.Read(key)
	}
	return &Auth{secret: key, password: password, secure: secure}
}

// Enabled is false when ADMIN_PASSWORD is not set (admin stays locked).
func (a *Auth) Enabled() bool { return a.password != "" }

func (a *Auth) sign(msg string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(msg))
	return hex.EncodeToString(m.Sum(nil))
}

func (a *Auth) CheckPassword(pw string) bool {
	if a.password == "" {
		return false
	}
	h1 := sha256.Sum256([]byte(pw))
	h2 := sha256.Sum256([]byte(a.password))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

func (a *Auth) Start(w http.ResponseWriter) {
	exp := strconv.FormatInt(time.Now().Add(sessionTTL).Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    exp + "." + a.sign("session:"+exp),
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (a *Auth) End(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (a *Auth) expiry(r *http.Request) (string, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", false
	}
	exp, sig, ok := strings.Cut(c.Value, ".")
	if !ok {
		return "", false
	}
	if !hmac.Equal([]byte(sig), []byte(a.sign("session:"+exp))) {
		return "", false
	}
	ts, err := strconv.ParseInt(exp, 10, 64)
	if err != nil || time.Now().Unix() > ts {
		return "", false
	}
	return exp, true
}

func (a *Auth) LoggedIn(r *http.Request) bool {
	_, ok := a.expiry(r)
	return ok
}

func (a *Auth) CSRFToken(r *http.Request) string {
	exp, ok := a.expiry(r)
	if !ok {
		return ""
	}
	return a.sign("csrf:" + exp)
}

func (a *Auth) CheckCSRF(r *http.Request) bool {
	want := a.CSRFToken(r)
	got := r.FormValue("csrf")
	return want != "" && hmac.Equal([]byte(want), []byte(got))
}

// ---- rate limiter ----

type Limiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	max    int
	window time.Duration
}

func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{hits: map[string][]time.Time{}, max: max, window: window}
}

// Allow records an attempt and reports whether it is within the limit.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)
	old := l.hits[key]
	kept := make([]time.Time, 0, len(old)+1)
	for _, t := range old {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	if len(l.hits) > 20000 { // safety valve against memory growth
		l.hits = map[string][]time.Time{key: l.hits[key]}
	}
	return true
}

// ClientIP is best-effort (behind Render's proxy the real IP is in X-Forwarded-For).
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if ip := strings.TrimSpace(first); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
