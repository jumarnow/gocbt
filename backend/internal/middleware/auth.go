package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
)

type contextKey string

const subjectContextKey contextKey = "auth_subject"

func SubjectFromContext(ctx context.Context) *domain.AuthSubject {
	val, _ := ctx.Value(subjectContextKey).(*domain.AuthSubject)
	return val
}

func CORS(cfg *config.Config) func(http.Handler) http.Handler {
	allowedOrigin := cfg.CORSAllowedOrigin
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (allowedOrigin == "*" || origin == allowedOrigin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Authenticate(authSvc *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ExtractToken(r)
			if token == "" {
				response.Error(w, http.StatusUnauthorized, "Sesi login tidak ditemukan. Silakan login kembali.", "UNAUTHENTICATED")
				return
			}

			subject, err := authSvc.VerifyToken(r.Context(), token)
			if err != nil {
				if errors.Is(err, service.ErrSessionMismatch) {
					response.Error(w, http.StatusUnauthorized, "Akun Anda telah login di perangkat lain. Silakan login kembali.", "SESSION_CONFLICT")
					return
				}
				if errors.Is(err, service.ErrSchoolInactive) {
					response.Error(w, http.StatusForbidden, "Sekolah Anda sedang dinonaktifkan oleh administrator.", "SCHOOL_INACTIVE")
					return
				}
				response.Error(w, http.StatusUnauthorized, "Sesi tidak valid atau telah kedaluwarsa.", "UNAUTHENTICATED")
				return
			}

			ctx := context.WithValue(r.Context(), subjectContextKey, subject)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject := SubjectFromContext(r.Context())
			if subject == nil {
				response.Error(w, http.StatusUnauthorized, "Silakan login terlebih dahulu.", "UNAUTHENTICATED")
				return
			}
			if _, ok := allowed[subject.Role]; !ok {
				response.Error(w, http.StatusForbidden, "Anda tidak memiliki izin mengakses sumber daya ini.", "FORBIDDEN")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func SubscriptionGuard(subSvc *service.SubscriptionService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject := SubjectFromContext(r.Context())
			if subject == nil || subject.SchoolID == nil {
				next.ServeHTTP(w, r)
				return
			}

			schoolID := *subject.SchoolID
			if !subSvc.IsSchoolActive(r.Context(), schoolID) {
				if r.URL.Path == "/api/auth/logout" || r.URL.Path == "/api/auth/stop-impersonation" || r.URL.Path == "/api/student/logout" {
					next.ServeHTTP(w, r)
					return
				}
				response.Error(w, http.StatusForbidden, "Sekolah Anda sedang dinonaktifkan oleh administrator.", "SCHOOL_INACTIVE")
				return
			}

			if !subSvc.IsSchoolExpired(r.Context(), schoolID) {
				next.ServeHTTP(w, r)
				return
			}

			// Allow auth endpoints and read-only requests when subscription is expired
			if r.Method == http.MethodGet || r.Method == http.MethodHead ||
				strings.HasPrefix(r.URL.Path, "/api/auth/") ||
				r.URL.Path == "/api/student/logout" {
				next.ServeHTTP(w, r)
				return
			}

			response.Error(w, http.StatusForbidden, "Masa aktif sewa sekolah telah habis. Hubungi administrator back-office untuk perpanjangan.", "SUBSCRIPTION_EXPIRED")
		})
	}
}

func ExtractToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if cookie, err := r.Cookie("cbt_token"); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}
