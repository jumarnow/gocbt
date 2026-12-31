package middleware

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"cbt-backend/internal/response"
)

// IsHTTPS reports whether the incoming request arrived over TLS directly or via a trusted proxy header.
func IsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
		first := strings.TrimSpace(strings.Split(proto, ",")[0])
		return strings.EqualFold(first, "https")
	}
	return false
}

// SecurityHeaders adds baseline HTTP security headers to all responses.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		if IsHTTPS(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

type rateEntry struct {
	count   int
	resetAt time.Time
}

// RateLimiter enforces a simple fixed-window request cap per client IP.
// Expired buckets are pruned lazily so no background goroutine is leaked.
type RateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	entries     map[string]rateEntry
	lastCleanup time.Time
	message     string
}

func NewRateLimiter(limit int, window time.Duration, message string) *RateLimiter {
	if strings.TrimSpace(message) == "" {
		message = "Terlalu banyak percobaan. Silakan tunggu beberapa saat lalu coba lagi."
	}
	return &RateLimiter{
		limit:       limit,
		window:      window,
		entries:     make(map[string]rateEntry),
		lastCleanup: time.Now(),
		message:     message,
	}
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		allowed, retryAfter := rl.allow(ip, time.Now())
		if !allowed {
			secs := int(math.Ceil(retryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", fmt.Sprintf("%d", secs))
			response.Error(w, http.StatusTooManyRequests, rl.message, "RATE_LIMITED")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) >= rl.window {
		for k, e := range rl.entries {
			if !now.Before(e.resetAt) {
				delete(rl.entries, k)
			}
		}
		rl.lastCleanup = now
	}

	e, ok := rl.entries[key]
	if !ok || !now.Before(e.resetAt) {
		rl.entries[key] = rateEntry{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, 0
	}

	if e.count >= rl.limit {
		return false, e.resetAt.Sub(now)
	}

	e.count++
	rl.entries[key] = e
	return true, 0
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
