package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
)

var invalidFileCharsRe = regexp.MustCompile(`[/\\:*?"<>|]+`)

type BackofficeHandler struct {
	cfg            *config.Config
	repo           *repository.BackofficeRepository
	examRepo       *repository.ExamRepository
	studentExamRepo *repository.StudentExamRepository
	masterRepo     *repository.MasterRepository
	subSvc         *service.SubscriptionService
	storage        *service.StorageService
}

func NewBackofficeHandler(
	cfg *config.Config,
	repo *repository.BackofficeRepository,
	examRepo *repository.ExamRepository,
	studentExamRepo *repository.StudentExamRepository,
	masterRepo *repository.MasterRepository,
	subSvc *service.SubscriptionService,
	storage *service.StorageService,
) *BackofficeHandler {
	return &BackofficeHandler{
		cfg:             cfg,
		repo:            repo,
		examRepo:        examRepo,
		studentExamRepo: studentExamRepo,
		masterRepo:      masterRepo,
		subSvc:          subSvc,
		storage:         storage,
	}
}

// --- DASHBOARDS ---

func (h *BackofficeHandler) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	data, err := h.repo.GetAdminDashboard(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat dashboard admin.")
		return
	}
	data["license"] = h.subSvc.GetSchoolLicenseInfo(r.Context(), schoolID)
	response.OK(w, "", data)
}

func (h *BackofficeHandler) TeacherDashboard(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	subject := middleware.SubjectFromContext(r.Context())
	data, err := h.repo.GetTeacherDashboard(r.Context(), schoolID, subject.ID, subject.LessonIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat dashboard guru.")
		return
	}
	response.OK(w, "", data)
}

// --- REPORTS & MANUAL GRADING ---

func (h *BackofficeHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	_, page, perPage := parsePagination(r, 15)
	lesson := r.URL.Query().Get("lesson")
	classroom := r.URL.Query().Get("classroom")
	status := r.URL.Query().Get("status")

	items, total, err := h.repo.ListReportExams(r.Context(), schoolID, lesson, classroom, status, teacherLessonScope(r), page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat laporan ujian.")
		return
	}
	lessons, _ := h.masterRepo.ListAllLessons(r.Context(), schoolID)
	classrooms, _ := h.masterRepo.ListAllClassrooms(r.Context(), schoolID)

	response.OK(w, "", map[string]any{
		"exams":             items,
		"unique_lessons":    lessons,
		"unique_classrooms": classrooms,
		"meta": map[string]any{
			"current_page": page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    maxInt(1, int((total+int64(perPage)-1)/int64(perPage))),
		},
	})
}

func (h *BackofficeHandler) ShowReport(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	exam, err := h.examRepo.FindExamByID(r.Context(), schoolID, examID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var classroomID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("classroom_id")); raw != "" {
		if cid, err := strconv.ParseInt(raw, 10, 64); err == nil && cid > 0 {
			classroomID = &cid
		}
	}
	_, page, perPage := parsePagination(r, 20)

	data, err := h.repo.GetReportExamDetail(r.Context(), schoolID, examID, classroomID, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat detail laporan.")
		return
	}
	response.OK(w, "", data)
}

func (h *BackofficeHandler) AnalyzeReport(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, ok1 := parseIDParam(r, "id")
	studentID, ok2 := parseIDParam(r, "studentId")
	if !ok1 || !ok2 {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}

	exam, err := h.examRepo.FindExamByID(r.Context(), schoolID, examID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	data, err := h.repo.AnalyzeStudentExam(r.Context(), schoolID, examID, studentID, h.studentExamRepo)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Data analisis tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat analisis jawaban.")
		return
	}
	response.OK(w, "", data)
}

func (h *BackofficeHandler) GradeAnswer(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	exam, err := h.examRepo.FindExamByID(r.Context(), schoolID, examID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var req struct {
		AnswerID    int64   `json:"answer_id"`
		ManualScore float64 `json:"manual_score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	if req.AnswerID <= 0 || req.ManualScore < 0 || req.ManualScore > 100 {
		response.ValidationError(w, "Skor harus antara 0 dan 100.", map[string]string{"manual_score": "Skor harus 0–100."})
		return
	}

	newGrade, err := h.repo.GradeManualAnswer(r.Context(), schoolID, examID, req.AnswerID, req.ManualScore, h.studentExamRepo)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Jawaban tidak ditemukan.")
		return
	}
	response.OK(w, "Skor berhasil disimpan.", map[string]float64{"grade": newGrade})
}

func (h *BackofficeHandler) RecalculateGrade(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, ok1 := parseIDParam(r, "id")
	studentID, ok2 := parseIDParam(r, "studentId")
	if !ok1 || !ok2 {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	exam, err := h.examRepo.FindExamByID(r.Context(), schoolID, examID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	newGrade, err := h.repo.RecalculateStudentGrade(r.Context(), schoolID, examID, studentID, nil, h.studentExamRepo)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Data nilai tidak ditemukan.")
		return
	}
	response.OK(w, fmt.Sprintf("Nilai berhasil dihitung ulang: %.2f", newGrade), map[string]float64{"grade": newGrade})
}

func (h *BackofficeHandler) UnblockStudent(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	gradeID, ok := parseIDParam(r, "gradeId")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID grade tidak valid.")
		return
	}
	if err := h.repo.UnblockGrade(r.Context(), schoolID, gradeID, teacherLessonScope(r)); err != nil {
		if err.Error() == "forbidden" {
			response.Error(w, http.StatusForbidden, "Akses ditolak.")
			return
		}
		response.Error(w, http.StatusNotFound, "Data nilai tidak ditemukan.")
		return
	}
	response.OK(w, "Blokir siswa berhasil direset.", nil)
}

func (h *BackofficeHandler) FinalizeStudent(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	gradeID, ok := parseIDParam(r, "gradeId")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID grade tidak valid.")
		return
	}
	finalGrade, err := h.repo.FinalizeGrade(r.Context(), schoolID, gradeID, teacherLessonScope(r), h.studentExamRepo)
	if err != nil {
		if err.Error() == "forbidden" {
			response.Error(w, http.StatusForbidden, "Akses ditolak.")
			return
		}
		response.Error(w, http.StatusNotFound, "Data nilai tidak ditemukan.")
		return
	}
	response.OK(w, fmt.Sprintf("Ujian siswa berhasil difinalisasi. Nilai: %.2f", finalGrade), map[string]float64{"grade": finalGrade})
}

func (h *BackofficeHandler) ExportReportExcel(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, err := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("exam_id")), 10, 64)
	if err != nil || examID <= 0 {
		response.Error(w, http.StatusBadRequest, "exam_id wajib diisi.")
		return
	}
	var classroomID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("classroom_id")); raw != "" {
		if cid, err := strconv.ParseInt(raw, 10, 64); err == nil && cid > 0 {
			classroomID = &cid
		}
	}

	exam, rawRows, err := h.repo.GetGradesForExport(r.Context(), schoolID, examID, classroomID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	exportRows := make([]service.GradeExportRow, 0, len(rawRows))
	for _, m := range rawRows {
		exportRows = append(exportRows, service.GradeExportRow{
			StudentName:  m["student_name"].(string),
			SessionTitle: m["session_title"].(string),
			Classroom:    m["classroom"].(string),
			LessonTitle:  m["lesson_title"].(string),
			TotalCorrect: m["total_correct"].(int),
			Grade:        m["grade"].(float64),
		})
	}

	xlsxBytes, err := service.GenerateGradesReportExcel(exam.Title, exportRows, h.cfg.Location)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengekspor laporan Excel.")
		return
	}

	lessonTitle := "Ujian"
	if exam.Lesson != nil {
		lessonTitle = exam.Lesson.Title
	}
	rawName := fmt.Sprintf("Laporan %s - %s - %s.xlsx", exam.Title, lessonTitle, time.Now().In(h.cfg.Location).Format("2006-01-02 15-04"))
	safeName := invalidFileCharsRe.ReplaceAllString(rawName, "-")

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	_, _ = w.Write(xlsxBytes)
}

// --- LIVE MONITORING ---

func (h *BackofficeHandler) ListMonitoringSessions(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	items, _, err := h.examRepo.ListExamSessions(r.Context(), schoolID, "", teacherLessonScope(r), 1, 100)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar sesi.")
		return
	}
	response.OK(w, "", items)
}

func (h *BackofficeHandler) ShowMonitoring(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	sessionID, ok := parseIDParam(r, "sessionId")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	session, err := h.examRepo.FindExamSessionByID(r.Context(), schoolID, sessionID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && session.Exam != nil && !containsInt64(scope, session.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")
	_, page, perPage := parsePagination(r, 20)

	data, err := h.repo.GetSessionMonitoring(r.Context(), schoolID, sessionID, search, status, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat monitoring sesi.")
		return
	}
	response.OK(w, "", data)
}

func (h *BackofficeHandler) ResetStudentLogin(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	studentID, ok := parseIDParam(r, "studentId")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID siswa tidak valid.")
		return
	}
	if err := h.repo.ResetStudentLoginSession(r.Context(), schoolID, studentID); err != nil {
		response.Error(w, http.StatusNotFound, "Siswa tidak ditemukan.")
		return
	}
	response.OK(w, "Sesi login siswa direset. Siswa dapat login kembali di perangkat baru.", nil)
}

// --- PRINT EXAM CARDS ---

func (h *BackofficeHandler) PrintCardsConfig(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	setting, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi kartu.")
		return
	}
	subject := middleware.SubjectFromContext(r.Context())

	response.OK(w, "", map[string]any{
		"card_config":       service.ResolveExamCardConfig(setting.ExamCardSettings, nil),
		"card_metadata":     service.ExamCardMetadata(),
		"can_edit_template": subject != nil && subject.Role == "admin",
		"setting": map[string]any{
			"app_name": setting.AppName,
			"app_logo": setting.AppLogo,
		},
	})
}

func (h *BackofficeHandler) PrintCardsClassroomStudents(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	classroomID, ok := parseIDParam(r, "classroomId")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID kelas tidak valid.")
		return
	}
	students, err := h.repo.GetStudentsByClassroomID(r.Context(), schoolID, classroomID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat siswa kelas.")
		return
	}
	response.OK(w, "", students)
}

func (h *BackofficeHandler) UpdatePrintCardTemplate(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload multipart tidak valid.")
		return
	}
	rawCfg := strings.TrimSpace(r.FormValue("card_config"))
	if rawCfg == "" {
		response.ValidationError(w, "card_config wajib diisi.", map[string]string{"card_config": "Konfigurasi wajib diisi."})
		return
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(rawCfg), &decoded); err != nil {
		response.ValidationError(w, "Format konfigurasi kartu tidak valid.", map[string]string{"card_config": "JSON tidak valid."})
		return
	}

	setting, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat pengaturan.")
		return
	}
	existing := service.ResolveExamCardConfig(setting.ExamCardSettings, nil)
	resolved := service.ResolveExamCardConfig(nil, decoded)

	// Preserve/handle secondary_logo & signature_image
	designMap, _ := resolved["design"].(map[string]any)
	extrasMap, _ := resolved["extras"].(map[string]any)
	existingDesign, _ := existing["design"].(map[string]any)
	existingExtras, _ := existing["extras"].(map[string]any)

	var oldSecLogo, oldSigImg *string
	if v, ok := existingDesign["secondary_logo"].(string); ok && v != "" {
		oldSecLogo = &v
	}
	if v, ok := existingExtras["signature_image"].(string); ok && v != "" {
		oldSigImg = &v
	}

	designMap["secondary_logo"] = oldSecLogo
	extrasMap["signature_image"] = oldSigImg

	if r.FormValue("remove_secondary_logo") == "1" || r.FormValue("remove_secondary_logo") == "true" {
		h.storage.DeleteSettingsImage(oldSecLogo)
		designMap["secondary_logo"] = nil
	}
	if f, _, err := r.FormFile("secondary_logo"); err == nil {
		defer func() { _ = f.Close() }()
		b, _ := io.ReadAll(io.LimitReader(f, service.MaxImageBytes+1))
		fname, imgErr := h.storage.StoreSettingsImageBytes(b)
		if imgErr != nil {
			response.ValidationError(w, imgErr.Error(), map[string]string{"secondary_logo": imgErr.Error()})
			return
		}
		h.storage.DeleteSettingsImage(oldSecLogo)
		designMap["secondary_logo"] = fname
	}

	if r.FormValue("remove_signature_image") == "1" || r.FormValue("remove_signature_image") == "true" {
		h.storage.DeleteSettingsImage(oldSigImg)
		extrasMap["signature_image"] = nil
	}
	if f, _, err := r.FormFile("signature_image"); err == nil {
		defer func() { _ = f.Close() }()
		b, _ := io.ReadAll(io.LimitReader(f, service.MaxImageBytes+1))
		fname, imgErr := h.storage.StoreSettingsImageBytes(b)
		if imgErr != nil {
			response.ValidationError(w, imgErr.Error(), map[string]string{"signature_image": imgErr.Error()})
			return
		}
		h.storage.DeleteSettingsImage(oldSigImg)
		extrasMap["signature_image"] = fname
	}

	finalJSON, _ := json.Marshal(resolved)
	if err := h.repo.UpdateExamCardSettings(r.Context(), schoolID, setting.ID, finalJSON); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan template kartu.")
		return
	}

	response.OK(w, "Desain kartu peserta berhasil disimpan!", map[string]any{"card_config": resolved})
}

func (h *BackofficeHandler) ResetPrintCardTemplate(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	setting, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err == nil && setting.ID > 0 {
		existing := service.ResolveExamCardConfig(setting.ExamCardSettings, nil)
		if d, ok := existing["design"].(map[string]any); ok {
			if v, ok := d["secondary_logo"].(string); ok && v != "" {
				h.storage.DeleteSettingsImage(&v)
			}
		}
		if e, ok := existing["extras"].(map[string]any); ok {
			if v, ok := e["signature_image"].(string); ok && v != "" {
				h.storage.DeleteSettingsImage(&v)
			}
		}
		_ = h.repo.UpdateExamCardSettings(r.Context(), schoolID, setting.ID, nil)
	}
	response.OK(w, "Desain kartu peserta dikembalikan ke default!", map[string]any{
		"card_config": service.DefaultExamCardConfig(),
	})
}

func (h *BackofficeHandler) BuildPrintCardsData(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		StudentIDs    []int64        `json:"student_ids"`
		PaperSize     string         `json:"paper_size"`
		CardOverrides map[string]any `json:"card_overrides"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.StudentIDs) == 0 {
		response.ValidationError(w, "Pilih minimal 1 siswa.", map[string]string{"student_ids": "Pilih minimal 1 siswa."})
		return
	}

	overrides := req.CardOverrides
	if overrides == nil {
		overrides = map[string]any{}
	}
	if req.PaperSize != "" {
		layoutOv, _ := overrides["layout"].(map[string]any)
		if layoutOv == nil {
			layoutOv = map[string]any{}
		}
		layoutOv["paper_size"] = req.PaperSize
		overrides["layout"] = layoutOv
	}

	setting, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat pengaturan.")
		return
	}

	cardConfig := service.ResolveExamCardConfig(setting.ExamCardSettings, overrides)
	students, err := h.repo.GetStudentsForPrintCards(r.Context(), schoolID, req.StudentIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data siswa.")
		return
	}

	extras, _ := cardConfig["extras"].(map[string]any)
	showQR, _ := extras["show_qr"].(bool)
	qrMode, _ := extras["qr_content"].(string)

	qrCodes := map[int64]string{}
	if showQR {
		for _, st := range students {
			payload := st.NISN
			if qrMode == "login_info" {
				b, _ := json.Marshal(map[string]string{
					"nisn":     st.NISN,
					"nama":     st.Name,
					"kelas":    st.Classroom,
					"password": st.Password,
				})
				payload = string(b)
			}
			if uri, err := service.GenerateQRDataURI(payload); err == nil {
				qrCodes[st.ID] = uri
			}
		}
	}

	response.OK(w, "", map[string]any{
		"students":    students,
		"card_config": cardConfig,
		"qr_codes":    qrCodes,
		"print_date":  time.Now().In(h.cfg.Location).Format("02 Jan 2006"),
		"setting": map[string]any{
			"app_name": setting.AppName,
			"app_logo": setting.AppLogo,
		},
	})
}

// --- SETTINGS & RESET DATA ---

func (h *BackofficeHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	s, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat pengaturan.")
		return
	}
	response.OK(w, "", s)
}

func (h *BackofficeHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Format form tidak valid.")
		return
	}

	appName := strings.TrimSpace(r.FormValue("app_name"))
	if appName == "" {
		response.ValidationError(w, "Nama aplikasi wajib diisi.", map[string]string{"app_name": "Nama aplikasi wajib diisi."})
		return
	}

	enableMin := r.FormValue("enable_min_time_submit") == "true" || r.FormValue("enable_min_time_submit") == "1"
	minTime, _ := strconv.Atoi(r.FormValue("min_time_submit"))
	if minTime < 0 {
		minTime = 0
	}

	enableAutoBlock := r.FormValue("enable_auto_block") == "true" || r.FormValue("enable_auto_block") == "1"
	enableFullscreen := r.FormValue("enable_fullscreen") == "true" || r.FormValue("enable_fullscreen") == "1"
	enableAutoRefresh := r.FormValue("enable_auto_refresh_token") == "true" || r.FormValue("enable_auto_refresh_token") == "1"
	autoRefreshTime, _ := strconv.Atoi(r.FormValue("auto_refresh_token_time"))
	if autoRefreshTime < 1 {
		autoRefreshTime = 15
	}

	cur, err := h.repo.GetFullSettings(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat pengaturan.")
		return
	}

	appLogo := cur.AppLogo
	if f, _, err := r.FormFile("app_logo"); err == nil {
		defer func() { _ = f.Close() }()
		b, _ := io.ReadAll(io.LimitReader(f, service.MaxImageBytes+1))
		fname, imgErr := h.storage.StoreSettingsImageBytes(b)
		if imgErr != nil {
			response.ValidationError(w, imgErr.Error(), map[string]string{"app_logo": imgErr.Error()})
			return
		}
		h.storage.DeleteSettingsImage(appLogo)
		appLogo = &fname
	}

	cur.AppName = appName
	cur.AppLogo = appLogo
	cur.EnableMinTimeSubmit = enableMin
	cur.MinTimeSubmit = minTime
	cur.EnableAutoBlock = enableAutoBlock
	cur.EnableFullscreen = enableFullscreen
	cur.EnableAutoRefreshToken = enableAutoRefresh
	cur.AutoRefreshTokenTime = autoRefreshTime

	updated, err := h.repo.UpdateSettings(r.Context(), schoolID, cur)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui pengaturan.")
		return
	}
	response.OK(w, "Pengaturan berhasil disimpan.", updated)
}

func (h *BackofficeHandler) ResetData(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		PIN string `json:"pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	pin := strings.TrimSpace(req.PIN)
	if subtle.ConstantTimeCompare([]byte(pin), []byte(h.cfg.ResetDataPIN)) != 1 {
		response.ValidationError(w, "PIN yang dimasukkan salah.", map[string]string{"pin": "PIN yang dimasukkan salah."})
		return
	}

	if err := h.repo.ResetAcademicData(r.Context(), schoolID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mereset data akademik.")
		return
	}
	response.OK(w, "Semua data akademik sekolah ini berhasil direset!", nil)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
