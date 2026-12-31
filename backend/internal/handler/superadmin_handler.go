package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cbt-backend/internal/config"
	"cbt-backend/internal/middleware"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
	"golang.org/x/crypto/bcrypt"
)

var schoolDateOnlyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type SuperAdminHandler struct {
	cfg        *config.Config
	repo       *repository.SuperAdminRepository
	authRepo   *repository.AuthRepository
	authSvc    *service.AuthService
	subSvc     *service.SubscriptionService
	metricsSvc *service.SystemMetricsService
}

func NewSuperAdminHandler(
	cfg *config.Config,
	repo *repository.SuperAdminRepository,
	authRepo *repository.AuthRepository,
	authSvc *service.AuthService,
	subSvc *service.SubscriptionService,
	metricsSvc *service.SystemMetricsService,
) *SuperAdminHandler {
	return &SuperAdminHandler{
		cfg:        cfg,
		repo:       repo,
		authRepo:   authRepo,
		authSvc:    authSvc,
		subSvc:     subSvc,
		metricsSvc: metricsSvc,
	}
}

func (h *SuperAdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetDashboard(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat dashboard back-office.")
		return
	}
	response.OK(w, "", data)
}

func (h *SuperAdminHandler) SystemMetrics(w http.ResponseWriter, r *http.Request) {
	if h.metricsSvc == nil {
		response.Error(w, http.StatusInternalServerError, "Layanan metrik sistem belum tersedia.")
		return
	}
	metrics, err := h.metricsSvc.Collect(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membaca metrik CPU dan RAM server.")
		return
	}
	response.OK(w, "", metrics)
}

func (h *SuperAdminHandler) ListProcesses(w http.ResponseWriter, r *http.Request) {
	if h.metricsSvc == nil {
		response.Error(w, http.StatusInternalServerError, "Layanan metrik sistem belum tersedia.")
		return
	}
	qParams := r.URL.Query()
	sortBy := qParams.Get("sort")
	sortDir := qParams.Get("order")
	query := qParams.Get("q")

	limit := 50
	if rawLimit := strings.TrimSpace(qParams.Get("limit")); rawLimit != "" {
		if strings.EqualFold(rawLimit, "all") {
			limit = 0
		} else if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed >= 0 {
			limit = parsed
		}
	}

	data, err := h.metricsSvc.CollectProcesses(r.Context(), sortBy, sortDir, query, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar proses server.")
		return
	}
	response.OK(w, "", data)
}

func (h *SuperAdminHandler) LiveExams(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	data, err := h.repo.GetLiveExams(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat monitoring ujian berlangsung.")
		return
	}
	response.OK(w, "", data)
}

// --- SCHOOLS ---

func (h *SuperAdminHandler) ListSchools(w http.ResponseWriter, r *http.Request) {
	q, page, perPage := parsePagination(r, 10)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	items, total, err := h.repo.ListSchools(r.Context(), q, status, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar sekolah.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *SuperAdminHandler) ListAllSchools(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListAllSchools(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar sekolah.")
		return
	}
	response.OK(w, "", items)
}

func (h *SuperAdminHandler) ShowSchool(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sekolah tidak valid.")
		return
	}
	school, err := h.repo.FindSchoolByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Sekolah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat detail sekolah.")
		return
	}
	response.OK(w, "", school)
}

type schoolPayload struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Address     string  `json:"address"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
	IsActive    *bool   `json:"is_active"`
	MaxStudents *int    `json:"max_students"`
	ExpiredAt   *string `json:"expired_at"`
}

func (h *SuperAdminHandler) CreateSchool(w http.ResponseWriter, r *http.Request) {
	var req schoolPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	input, errs := h.validateSchoolPayload(r, req, 0)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	school, err := h.repo.CreateSchool(r.Context(), input)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan sekolah.")
		return
	}
	response.Created(w, "Sekolah berhasil ditambahkan.", school)
}

func (h *SuperAdminHandler) UpdateSchool(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sekolah tidak valid.")
		return
	}
	var req schoolPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	input, errs := h.validateSchoolPayload(r, req, id)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	school, err := h.repo.UpdateSchool(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Sekolah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui sekolah.")
		return
	}
	h.subSvc.ClearSchoolCache(id)
	response.OK(w, "Data sekolah berhasil diperbarui.", school)
}

func (h *SuperAdminHandler) DeleteSchool(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sekolah tidak valid.")
		return
	}
	if err := h.repo.DeleteSchool(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Sekolah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus sekolah.")
		return
	}
	h.subSvc.ClearSchoolCache(id)
	response.OK(w, "Sekolah berhasil dihapus.", nil)
}

func (h *SuperAdminHandler) validateSchoolPayload(r *http.Request, req schoolPayload, excludeID int64) (repository.SchoolInput, map[string]string) {
	errs := map[string]string{}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		errs["name"] = "Nama sekolah wajib diisi."
	}

	code := nullableText(req.Code)
	if code != nil {
		exists, err := h.repo.SchoolCodeExists(r.Context(), *code, excludeID)
		if err != nil {
			errs["code"] = "Gagal memeriksa kode sekolah."
		} else if exists {
			errs["code"] = "Kode/NPSN sekolah sudah terdaftar."
		}
	}

	email := nullableText(req.Email)
	if email != nil && !strings.Contains(*email, "@") {
		errs["email"] = "Format email tidak valid."
	}

	if req.MaxStudents != nil && *req.MaxStudents < 1 {
		errs["max_students"] = "Batas maksimal siswa minimal 1 (atau kosongkan untuk unlimited)."
	}

	var expiredAt *time.Time
	if req.ExpiredAt != nil && strings.TrimSpace(*req.ExpiredAt) != "" {
		parsed, ok := h.parseSubscriptionDate(*req.ExpiredAt)
		if !ok {
			errs["expired_at"] = "Format tanggal masa aktif tidak valid (gunakan YYYY-MM-DD)."
		} else {
			expiredAt = &parsed
		}
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	return repository.SchoolInput{
		Name:        name,
		Code:        code,
		Address:     nullableText(req.Address),
		Phone:       nullableText(req.Phone),
		Email:       email,
		IsActive:    isActive,
		MaxStudents: req.MaxStudents,
		ExpiredAt:   expiredAt,
	}, errs
}

func (h *SuperAdminHandler) parseSubscriptionDate(raw string) (time.Time, bool) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return time.Time{}, false
	}
	if schoolDateOnlyRe.MatchString(t) {
		if parsed, err := time.ParseInLocation("2006-01-02", t, h.cfg.Location); err == nil {
			endOfDay := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, h.cfg.Location)
			return endOfDay, true
		}
		return time.Time{}, false
	}
	return parseFlexibleTime(t, h.cfg.Location)
}

// --- SCHOOL ADMINISTRATORS ---

func (h *SuperAdminHandler) ListSchoolAdmins(w http.ResponseWriter, r *http.Request) {
	q, page, perPage := parsePagination(r, 10)
	var schoolID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("school_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			schoolID = &parsed
		}
	}

	items, total, err := h.repo.ListSchoolAdmins(r.Context(), q, schoolID, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar administrator sekolah.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *SuperAdminHandler) CreateSchoolAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SchoolID             int64  `json:"school_id"`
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
	if req.SchoolID <= 0 {
		errs["school_id"] = "Sekolah wajib dipilih."
	}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama administrator wajib diisi."
	}
	if strings.TrimSpace(req.Email) == "" || !strings.Contains(req.Email, "@") {
		errs["email"] = "Email tidak valid."
	}
	if len(req.Password) < 8 {
		errs["password"] = "Password minimal 8 karakter."
	} else if req.Password != req.PasswordConfirmation {
		errs["password_confirmation"] = "Konfirmasi password tidak cocok."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	schoolExists, err := h.repo.SchoolExists(r.Context(), req.SchoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa sekolah.")
		return
	}
	if !schoolExists {
		response.ValidationError(w, "Sekolah tidak ditemukan.", map[string]string{"school_id": "Sekolah tidak ditemukan."})
		return
	}

	taken, err := h.authRepo.UserEmailExistsExcluding(r.Context(), strings.TrimSpace(req.Email), 0)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa email.")
		return
	}
	if taken {
		response.ValidationError(w, "Email sudah terdaftar.", map[string]string{"email": "Email sudah terdaftar."})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memproses password.")
		return
	}

	user, err := h.repo.CreateSchoolAdmin(r.Context(), req.SchoolID, req.Name, req.Email, string(hash))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan administrator sekolah.")
		return
	}
	response.Created(w, "Administrator sekolah berhasil ditambahkan.", user)
}

func (h *SuperAdminHandler) UpdateSchoolAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}

	var req struct {
		SchoolID             int64  `json:"school_id"`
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
	if req.SchoolID <= 0 {
		errs["school_id"] = "Sekolah wajib dipilih."
	}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama administrator wajib diisi."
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
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	schoolExists, err := h.repo.SchoolExists(r.Context(), req.SchoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa sekolah.")
		return
	}
	if !schoolExists {
		response.ValidationError(w, "Sekolah tidak ditemukan.", map[string]string{"school_id": "Sekolah tidak ditemukan."})
		return
	}

	taken, err := h.authRepo.UserEmailExistsExcluding(r.Context(), strings.TrimSpace(req.Email), id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa email.")
		return
	}
	if taken {
		response.ValidationError(w, "Email sudah terdaftar.", map[string]string{"email": "Email sudah terdaftar."})
		return
	}

	var hashPtr *string
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal memproses password.")
			return
		}
		hStr := string(hash)
		hashPtr = &hStr
	}

	user, err := h.repo.UpdateSchoolAdmin(r.Context(), id, req.SchoolID, req.Name, req.Email, hashPtr)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Administrator sekolah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui administrator sekolah.")
		return
	}
	response.OK(w, "Administrator sekolah berhasil diperbarui.", user)
}

func (h *SuperAdminHandler) DeleteSchoolAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	if err := h.repo.DeleteSchoolAdmin(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Administrator sekolah tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus administrator sekolah.")
		return
	}
	response.OK(w, "Administrator sekolah berhasil dihapus.", nil)
}

func (h *SuperAdminHandler) ImpersonateSchoolAdmin(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject == nil || subject.Role != "superadmin" || subject.Impersonating {
		response.Error(w, http.StatusForbidden, "Hanya superadmin aktif yang dapat melakukan impersonasi.")
		return
	}

	targetID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID administrator sekolah tidak valid.")
		return
	}

	token, impersonated, err := h.authSvc.ImpersonateSchoolAdmin(r.Context(), subject.ID, targetID)
	if err != nil {
		if errors.Is(err, service.ErrImpersonateTarget) {
			response.Error(w, http.StatusNotFound, "Administrator sekolah tidak ditemukan.")
			return
		}
		if errors.Is(err, service.ErrSchoolInactive) {
			response.Error(w, http.StatusForbidden, "Sekolah administrator ini sedang nonaktif.", "SCHOOL_INACTIVE")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memulai sesi impersonasi.")
		return
	}

	payload := buildAuthSessionPayload(r.Context(), h.cfg, h.authSvc, h.subSvc, token, impersonated)

	setAuthCookie(w, r, token)
	response.OK(w, "Berhasil masuk sebagai administrator sekolah.", payload)
}
