package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"cbt-backend/internal/middleware"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

type MasterHandler struct {
	repo        *repository.MasterRepository
	authRepo    *repository.AuthRepository
	subSvc      *service.SubscriptionService
	studentXlsx *service.StudentExcelService
}

func NewMasterHandler(
	repo *repository.MasterRepository,
	authRepo *repository.AuthRepository,
	subSvc *service.SubscriptionService,
	studentXlsx *service.StudentExcelService,
) *MasterHandler {
	return &MasterHandler{
		repo:        repo,
		authRepo:    authRepo,
		subSvc:      subSvc,
		studentXlsx: studentXlsx,
	}
}

func requireSchoolID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	subject := middleware.SubjectFromContext(r.Context())
	if subject == nil || subject.SchoolID == nil || *subject.SchoolID <= 0 {
		response.Error(w, http.StatusForbidden, "Akses ditolak: akun ini tidak terhubung ke sekolah.", "FORBIDDEN")
		return 0, false
	}
	return *subject.SchoolID, true
}

func parsePagination(r *http.Request, defaultPerPage int) (string, int, int) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(r.URL.Query().Get("per_page"))
	if err != nil || perPage < 1 {
		perPage = defaultPerPage
	}
	switch perPage {
	case 10, 20, 25, 50, 100:
	default:
		perPage = defaultPerPage
	}
	return q, page, perPage
}

func parseIDParam(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// --- LESSONS ---

func (h *MasterHandler) ListLessons(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	var allowedIDs []int64
	subject := middleware.SubjectFromContext(r.Context())
	if subject != nil && subject.Role == "guru" {
		allowedIDs = subject.LessonIDs
		if allowedIDs == nil {
			allowedIDs = []int64{}
		}
	}

	items, total, err := h.repo.ListLessons(r.Context(), schoolID, q, page, perPage, allowedIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat mata pelajaran.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *MasterHandler) ListAllLessons(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	items, err := h.repo.ListAllLessons(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar mata pelajaran.")
		return
	}
	response.OK(w, "", items)
}

func (h *MasterHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama mata pelajaran wajib diisi."})
		return
	}

	exists, err := h.repo.LessonTitleExists(r.Context(), schoolID, title, 0)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa mata pelajaran.")
		return
	}
	if exists {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama mata pelajaran sudah terdaftar."})
		return
	}

	item, err := h.repo.CreateLesson(r.Context(), schoolID, title)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan mata pelajaran.")
		return
	}
	response.Created(w, "Mata pelajaran berhasil ditambahkan.", item)
}

func (h *MasterHandler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama mata pelajaran wajib diisi."})
		return
	}

	exists, err := h.repo.LessonTitleExists(r.Context(), schoolID, title, id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa mata pelajaran.")
		return
	}
	if exists {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama mata pelajaran sudah terdaftar."})
		return
	}

	item, err := h.repo.UpdateLesson(r.Context(), schoolID, id, title)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Mata pelajaran tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui mata pelajaran.")
		return
	}
	response.OK(w, "Mata pelajaran berhasil diperbarui.", item)
}

func (h *MasterHandler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	if err := h.repo.DeleteLesson(r.Context(), schoolID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Mata pelajaran tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus mata pelajaran.")
		return
	}
	response.OK(w, "Mata pelajaran berhasil dihapus.", nil)
}

// --- CLASSROOMS ---

func (h *MasterHandler) ListClassrooms(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	items, total, err := h.repo.ListClassrooms(r.Context(), schoolID, q, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat kelas.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *MasterHandler) ListAllClassrooms(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	items, err := h.repo.ListAllClassrooms(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar kelas.")
		return
	}
	response.OK(w, "", items)
}

func (h *MasterHandler) CreateClassroom(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama kelas wajib diisi."})
		return
	}

	exists, err := h.repo.ClassroomTitleExists(r.Context(), schoolID, title, 0)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa kelas.")
		return
	}
	if exists {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama kelas sudah terdaftar."})
		return
	}

	item, err := h.repo.CreateClassroom(r.Context(), schoolID, title)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan kelas.")
		return
	}
	response.Created(w, "Kelas berhasil ditambahkan.", item)
}

func (h *MasterHandler) UpdateClassroom(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama kelas wajib diisi."})
		return
	}

	exists, err := h.repo.ClassroomTitleExists(r.Context(), schoolID, title, id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa kelas.")
		return
	}
	if exists {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"title": "Nama kelas sudah terdaftar."})
		return
	}

	item, err := h.repo.UpdateClassroom(r.Context(), schoolID, id, title)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Kelas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui kelas.")
		return
	}
	response.OK(w, "Kelas berhasil diperbarui.", item)
}

func (h *MasterHandler) DeleteClassroom(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	if err := h.repo.DeleteClassroom(r.Context(), schoolID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Kelas tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus kelas.")
		return
	}
	response.OK(w, "Kelas berhasil dihapus.", nil)
}

// --- TEACHERS (USERS) ---

func (h *MasterHandler) ListTeachers(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 10)
	items, total, err := h.repo.ListTeachers(r.Context(), schoolID, q, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data guru.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *MasterHandler) CreateTeacher(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		Name                 string  `json:"name"`
		Email                string  `json:"email"`
		Password             string  `json:"password"`
		PasswordConfirmation string  `json:"password_confirmation"`
		LessonIDs            []int64 `json:"lesson_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama guru wajib diisi."
	}
	if strings.TrimSpace(req.Email) == "" || !strings.Contains(req.Email, "@") {
		errs["email"] = "Email tidak valid."
	}
	if len(req.Password) < 8 {
		errs["password"] = "Password minimal 8 karakter."
	} else if req.Password != req.PasswordConfirmation {
		errs["password_confirmation"] = "Konfirmasi password tidak cocok."
	}
	if len(req.LessonIDs) == 0 {
		errs["lesson_ids"] = "Pilih minimal 1 mata pelajaran."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	lessonsOK, err := h.repo.LessonsBelongToSchool(r.Context(), schoolID, req.LessonIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa mata pelajaran.")
		return
	}
	if !lessonsOK {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"lesson_ids": "Mata pelajaran tidak ditemukan pada sekolah ini."})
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

	user, err := h.repo.CreateTeacher(r.Context(), schoolID, req.Name, req.Email, string(hash), req.LessonIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan guru.")
		return
	}
	response.Created(w, "Guru berhasil ditambahkan.", user)
}

func (h *MasterHandler) UpdateTeacher(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	var req struct {
		Name                 string  `json:"name"`
		Email                string  `json:"email"`
		Password             string  `json:"password"`
		PasswordConfirmation string  `json:"password_confirmation"`
		LessonIDs            []int64 `json:"lesson_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama guru wajib diisi."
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
	if len(req.LessonIDs) == 0 {
		errs["lesson_ids"] = "Pilih minimal 1 mata pelajaran."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	lessonsOK, err := h.repo.LessonsBelongToSchool(r.Context(), schoolID, req.LessonIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa mata pelajaran.")
		return
	}
	if !lessonsOK {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"lesson_ids": "Mata pelajaran tidak ditemukan pada sekolah ini."})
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

	user, err := h.repo.UpdateTeacher(r.Context(), schoolID, id, req.Name, req.Email, hashPtr, req.LessonIDs)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Guru tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui guru.")
		return
	}
	response.OK(w, "Guru berhasil diperbarui.", user)
}

func (h *MasterHandler) DeleteTeacher(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	if err := h.repo.DeleteTeacher(r.Context(), schoolID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Guru tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus guru.")
		return
	}
	response.OK(w, "Guru berhasil dihapus.", nil)
}

// --- STUDENTS ---

func (h *MasterHandler) ListStudents(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	var classroomID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("classroom_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			classroomID = &parsed
		}
	}

	items, total, err := h.repo.ListStudents(r.Context(), schoolID, q, classroomID, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data siswa.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *MasterHandler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if h.subSvc.IsStudentLimitReachedForSchool(r.Context(), schoolID) {
		info := h.subSvc.GetSchoolLicenseInfo(r.Context(), schoolID)
		response.Error(w, http.StatusForbidden, fmt.Sprintf("Kuota maksimal siswa (%d siswa) telah penuh.", *info.MaxStudents), "STUDENT_QUOTA_REACHED")
		return
	}

	var req struct {
		Name                 string `json:"name"`
		NISN                 string `json:"nisn"`
		Gender               string `json:"gender"`
		ClassroomID          int64  `json:"classroom_id"`
		Password             string `json:"password"`
		PasswordConfirmation string `json:"password_confirmation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama siswa wajib diisi."
	}
	if strings.TrimSpace(req.NISN) == "" {
		errs["nisn"] = "NISN wajib diisi."
	}
	gender := strings.ToUpper(strings.TrimSpace(req.Gender))
	if gender != "L" && gender != "P" {
		errs["gender"] = "Jenis kelamin harus L atau P."
	}
	if req.ClassroomID <= 0 {
		errs["classroom_id"] = "Kelas wajib dipilih."
	}
	if req.Password == "" {
		errs["password"] = "Password wajib diisi."
	} else if req.Password != req.PasswordConfirmation {
		errs["password_confirmation"] = "Konfirmasi password tidak cocok."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	classOK, err := h.repo.ClassroomBelongsToSchool(r.Context(), schoolID, req.ClassroomID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa kelas.")
		return
	}
	if !classOK {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"classroom_id": "Kelas tidak ditemukan pada sekolah ini."})
		return
	}

	exists, err := h.repo.StudentNISNExists(r.Context(), req.NISN, 0)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa NISN.")
		return
	}
	if exists {
		response.ValidationError(w, "NISN sudah terdaftar.", map[string]string{"nisn": "NISN sudah terdaftar."})
		return
	}

	st, err := h.repo.CreateStudent(r.Context(), schoolID, req.ClassroomID, req.NISN, req.Name, req.Password, gender)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan siswa.")
		return
	}
	h.subSvc.ClearStudentCountCacheForSchool(schoolID)
	response.Created(w, "Siswa berhasil ditambahkan.", st)
}

func (h *MasterHandler) UpdateStudent(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}

	var req struct {
		Name                 string `json:"name"`
		NISN                 string `json:"nisn"`
		Gender               string `json:"gender"`
		ClassroomID          int64  `json:"classroom_id"`
		Password             string `json:"password"`
		PasswordConfirmation string `json:"password_confirmation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	errs := map[string]string{}
	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "Nama siswa wajib diisi."
	}
	if strings.TrimSpace(req.NISN) == "" {
		errs["nisn"] = "NISN wajib diisi."
	}
	gender := strings.ToUpper(strings.TrimSpace(req.Gender))
	if gender != "L" && gender != "P" {
		errs["gender"] = "Jenis kelamin harus L atau P."
	}
	if req.ClassroomID <= 0 {
		errs["classroom_id"] = "Kelas wajib dipilih."
	}
	if req.Password != "" && req.Password != req.PasswordConfirmation {
		errs["password_confirmation"] = "Konfirmasi password tidak cocok."
	}
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi gagal.", errs)
		return
	}

	classOK, err := h.repo.ClassroomBelongsToSchool(r.Context(), schoolID, req.ClassroomID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa kelas.")
		return
	}
	if !classOK {
		response.ValidationError(w, "Validasi gagal.", map[string]string{"classroom_id": "Kelas tidak ditemukan pada sekolah ini."})
		return
	}

	exists, err := h.repo.StudentNISNExists(r.Context(), req.NISN, id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa NISN.")
		return
	}
	if exists {
		response.ValidationError(w, "NISN sudah terdaftar.", map[string]string{"nisn": "NISN sudah terdaftar."})
		return
	}

	var pwdPtr *string
	if req.Password != "" {
		pwdPtr = &req.Password
	}

	st, err := h.repo.UpdateStudent(r.Context(), schoolID, id, req.ClassroomID, req.NISN, req.Name, pwdPtr, gender)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Siswa tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui siswa.")
		return
	}
	response.OK(w, "Siswa berhasil diperbarui.", st)
}

func (h *MasterHandler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	if err := h.repo.DeleteStudent(r.Context(), schoolID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Siswa tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus siswa.")
		return
	}
	h.subSvc.ClearStudentCountCacheForSchool(schoolID)
	response.OK(w, "Siswa berhasil dihapus.", nil)
}

func (h *MasterHandler) ExportStudentFormat(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	data, err := h.studentXlsx.GenerateFormat(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat template Excel siswa.")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="format-import-siswa.xlsx"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *MasterHandler) ImportStudents(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if h.subSvc.IsStudentLimitReachedForSchool(r.Context(), schoolID) {
		info := h.subSvc.GetSchoolLicenseInfo(r.Context(), schoolID)
		response.Error(w, http.StatusForbidden, fmt.Sprintf("Kuota maksimal siswa (%d siswa) telah penuh.", *info.MaxStudents), "STUDENT_QUOTA_REACHED")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membaca form upload.")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.ValidationError(w, "File Excel wajib diunggah.", map[string]string{"file": "File wajib diunggah."})
		return
	}
	defer func() { _ = file.Close() }()

	lowerName := strings.ToLower(header.Filename)
	if !strings.HasSuffix(lowerName, ".xlsx") {
		response.ValidationError(w, "Format file harus .xlsx.", map[string]string{"file": "Gunakan format .xlsx."})
		return
	}

	result, err := h.studentXlsx.Import(r.Context(), schoolID, file)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.OK(w, fmt.Sprintf("%d siswa berhasil diimport.", result.RowsImported), result)
}
