package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/middleware"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
)

type AuthHandler struct {
	cfg     *config.Config
	authSvc *service.AuthService
	subSvc  *service.SubscriptionService
}

func NewAuthHandler(cfg *config.Config, authSvc *service.AuthService, subSvc *service.SubscriptionService) *AuthHandler {
	return &AuthHandler{cfg: cfg, authSvc: authSvc, subSvc: subSvc}
}

func (h *AuthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.OK(w, "OK", map[string]string{"status": "healthy"})
}

func (h *AuthHandler) PublicSettings(w http.ResponseWriter, r *http.Request) {
	if raw := strings.TrimSpace(r.URL.Query().Get("school_id")); raw != "" {
		if sid, err := strconv.ParseInt(raw, 10, 64); err == nil && sid > 0 {
			setting, err := h.authSvc.GetSchoolPublicSetting(r.Context(), sid)
			if err == nil {
				response.OK(w, "", setting)
				return
			}
		}
	}

	if token := middleware.ExtractToken(r); token != "" {
		if subject, err := h.authSvc.VerifyToken(r.Context(), token); err == nil && subject.SchoolID != nil {
			setting, err := h.authSvc.GetSchoolPublicSetting(r.Context(), *subject.SchoolID)
			if err == nil {
				response.OK(w, "", setting)
				return
			}
		}
	}

	response.OK(w, "", &domain.PublicSetting{AppName: h.cfg.AppName})
}

func (h *AuthHandler) License(w http.ResponseWriter, r *http.Request) {
	if token := middleware.ExtractToken(r); token != "" {
		if subject, err := h.authSvc.VerifyToken(r.Context(), token); err == nil && subject.SchoolID != nil {
			response.OK(w, "", h.subSvc.GetSchoolLicenseInfo(r.Context(), *subject.SchoolID))
			return
		}
	}
	response.OK(w, "", h.subSvc.GetDefaultLicenseInfo())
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
		if errors.Is(err, service.ErrSchoolInactive) {
			response.Error(w, http.StatusForbidden, "Sekolah Anda sedang dinonaktifkan oleh administrator.", "SCHOOL_INACTIVE")
			return
		}
		response.Error(w, http.StatusUnauthorized, "Email atau Password salah.")
		return
	}

	payload := buildAuthSessionPayload(r.Context(), h.cfg, h.authSvc, h.subSvc, token, subject)
	setAuthCookie(w, r, token)
	response.OK(w, "Login berhasil.", payload)
}

func buildAuthSessionPayload(
	ctx context.Context,
	cfg *config.Config,
	authSvc *service.AuthService,
	subSvc *service.SubscriptionService,
	token string,
	subject *domain.AuthSubject,
) map[string]any {
	payload := map[string]any{
		"token": token,
		"user":  subject,
	}
	if subject != nil && subject.SchoolID != nil {
		if schoolSetting, err := authSvc.GetSchoolPublicSetting(ctx, *subject.SchoolID); err == nil {
			payload["school_setting"] = schoolSetting
		} else {
			payload["school_setting"] = &domain.PublicSetting{AppName: cfg.AppName}
		}
		payload["license"] = subSvc.GetSchoolLicenseInfo(ctx, *subject.SchoolID)
	} else {
		payload["license"] = nil
		payload["school_setting"] = &domain.PublicSetting{AppName: cfg.AppName}
	}
	return payload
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
		if errors.Is(err, service.ErrSchoolInactive) {
			response.Error(w, http.StatusForbidden, "Sekolah Anda sedang dinonaktifkan oleh administrator.", "SCHOOL_INACTIVE")
			return
		}
		response.Error(w, http.StatusUnauthorized, "NISN atau Password salah.")
		return
	}

	payload := map[string]any{
		"token": token,
		"user":  subject,
	}
	if subject.SchoolID != nil {
		if schoolSetting, err := h.authSvc.GetSchoolPublicSetting(r.Context(), *subject.SchoolID); err == nil {
			payload["school_setting"] = schoolSetting
		}
	}

	setAuthCookie(w, r, token)
	response.OK(w, "Login siswa berhasil.", payload)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	clearAuthCookie(w, r)
	response.OK(w, "Logout berhasil.", nil)
}

func (h *AuthHandler) StudentLogout(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject != nil && subject.Type == "student" {
		_ = h.authSvc.LogoutStudent(r.Context(), subject.ID)
	}
	clearAuthCookie(w, r)
	response.OK(w, "Logout siswa berhasil.", nil)
}

func (h *AuthHandler) StopImpersonation(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject == nil || !subject.Impersonating || subject.ImpersonatorID == nil {
		response.Error(w, http.StatusBadRequest, "Tidak sedang dalam mode impersonasi.")
		return
	}

	token, restored, err := h.authSvc.StopImpersonation(r.Context(), *subject.ImpersonatorID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Sesi impersonasi tidak valid.")
		return
	}

	payload := buildAuthSessionPayload(r.Context(), h.cfg, h.authSvc, h.subSvc, token, restored)
	setAuthCookie(w, r, token)
	response.OK(w, "Mode impersonasi dihentikan.", payload)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	payload := map[string]any{
		"user": subject,
	}
	if subject != nil && subject.SchoolID != nil {
		payload["license"] = h.subSvc.GetSchoolLicenseInfo(r.Context(), *subject.SchoolID)
		if schoolSetting, err := h.authSvc.GetSchoolPublicSetting(r.Context(), *subject.SchoolID); err == nil {
			payload["school_setting"] = schoolSetting
		}
	} else {
		payload["license"] = nil
	}
	response.OK(w, "", payload)
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject == nil || subject.Type != "user" {
		response.Error(w, http.StatusForbidden, "Profil hanya tersedia untuk akun Staff/Admin.")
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

func setAuthCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "cbt_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   middleware.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   12 * 3600,
	})
}

func clearAuthCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "cbt_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   middleware.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
