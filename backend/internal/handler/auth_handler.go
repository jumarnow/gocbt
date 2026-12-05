package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"cbt-backend/internal/middleware"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
)

type AuthHandler struct {
	authSvc *service.AuthService
	subSvc  *service.SubscriptionService
}

func NewAuthHandler(authSvc *service.AuthService, subSvc *service.SubscriptionService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, subSvc: subSvc}
}

func (h *AuthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.OK(w, "OK", map[string]string{"status": "healthy"})
}

func (h *AuthHandler) PublicSettings(w http.ResponseWriter, r *http.Request) {
	setting, err := h.authSvc.GetPublicSetting(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil pengaturan publik.")
		return
	}
	response.OK(w, "", setting)
}

func (h *AuthHandler) License(w http.ResponseWriter, r *http.Request) {
	info := h.subSvc.GetLicenseInfo(r.Context())
	response.OK(w, "", info)
}

func (h *AuthHandler) StaffLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Email) == "" {
		errs["email"] = "Email wajib diisi."
	}
	if req.Password == "" {
		errs["password"] = "Password wajib diisi."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	token, subject, err := h.authSvc.LoginStaff(r.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Email atau Password salah.")
		return
	}

	setAuthCookie(w, token)
	response.OK(w, "Login berhasil.", map[string]any{
		"token": token,
		"user":  subject,
	})
}

func (h *AuthHandler) StudentLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NISN     string `json:"nisn"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.NISN) == "" {
		errs["nisn"] = "NISN wajib diisi."
	}
	if req.Password == "" {
		errs["password"] = "Password wajib diisi."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	token, subject, err := h.authSvc.LoginStudent(r.Context(), req.NISN, req.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "NISN atau Password salah.")
		return
	}

	setAuthCookie(w, token)
	response.OK(w, "Login siswa berhasil.", map[string]any{
		"token": token,
		"user":  subject,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	clearAuthCookie(w)
	response.OK(w, "Logout berhasil.", nil)
}

func (h *AuthHandler) StudentLogout(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject != nil && subject.Type == "student" {
		_ = h.authSvc.LogoutStudent(r.Context(), subject.ID)
	}
	clearAuthCookie(w)
	response.OK(w, "Logout siswa berhasil.", nil)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	response.OK(w, "", map[string]any{
		"user":    subject,
		"license": h.subSvc.GetLicenseInfo(r.Context()),
	})
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject == nil || subject.Type != "user" {
		response.Error(w, http.StatusForbidden, "Profil hanya tersedia untuk akun Admin/Guru.")
		return
	}

	var req struct {
		Name                 string `json:"name"`
		Email                string `json:"email"`
		Password             string `json:"password"`
		PasswordConfirmation string `json:"password_confirmation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama wajib diisi."
	}
	if strings.TrimSpace(req.Email) == "" || !strings.Contains(req.Email, "@") {
		errs["email"] = "Email tidak valid."
	}
	if req.Password != "" {
		if len(req.Password) < 8 {
			errs["password"] = "Password minimal 8 karakter."
		} else if req.Password != req.PasswordConfirmation {
			errs["password_confirmation"] = "Konfirmasi password tidak cocok."
		}
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi profil gagal.", errs)
		return
	}

	updated, err := h.authSvc.UpdateProfile(r.Context(), subject.ID, req.Name, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			response.ValidationError(w, "Email sudah digunakan.", map[string]string{"email": "Email sudah digunakan."})
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui profil.")
		return
	}

	response.OK(w, "Profil berhasil diperbarui.", updated)
}

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "cbt_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   12 * 3600,
	})
}

func clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "cbt_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
