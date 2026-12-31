package middleware

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsHTTPS(t *testing.T) {
	reqHTTP := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	if IsHTTPS(reqHTTP) {
		t.Fatal("expected HTTP request not to be HTTPS")
	}

	reqProxy := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	reqProxy.Header.Set("X-Forwarded-Proto", "https, http")
	if !IsHTTPS(reqProxy) {
		t.Fatal("expected X-Forwarded-Proto https to be detected as HTTPS")
	}

	reqTLS := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	reqTLS.TLS = &tls.ConnectionState{}
	if !IsHTTPS(reqTLS) {
		t.Fatal("expected TLS request to be detected as HTTPS")
	}
}

func TestSecurityHeaders(t *testing.T) {
	handler := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	recHTTP := httptest.NewRecorder()
	reqHTTP := httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	handler.ServeHTTP(recHTTP, reqHTTP)

	if got := recHTTP.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected nosniff, got %q", got)
	}
	if got := recHTTP.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("expected DENY, got %q", got)
	}
	if got := recHTTP.Header().Get("Strict-Transport-Security"); got != "" {
		t.Fatalf("did not expect HSTS on plain HTTP, got %q", got)
	}

	recHTTPS := httptest.NewRecorder()
	reqHTTPS := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	reqHTTPS.Header.Set("X-Forwarded-Proto", "https")
	handler.ServeHTTP(recHTTPS, reqHTTPS)

	if got := recHTTPS.Header().Get("Strict-Transport-Security"); got == "" {
		t.Fatal("expected HSTS header on HTTPS request")
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute, "limit reached")
	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	recBlocked := httptest.NewRecorder()
	reqBlocked := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	reqBlocked.RemoteAddr = "192.0.2.10:54321"
	handler.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", recBlocked.Code)
	}
	if recBlocked.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}

	// Separate IP should still be allowed
	recOther := httptest.NewRecorder()
	reqOther := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	reqOther.RemoteAddr = "192.0.2.20:11111"
	handler.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusOK {
		t.Fatalf("other IP expected 200, got %d", recOther.Code)
	}
}
