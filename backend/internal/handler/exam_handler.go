package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/response"
)

type ExamHandler struct {
	cfg  *config.Config
	repo *repository.ExamRepository
}

func NewExamHandler(cfg *config.Config, repo *repository.ExamRepository) *ExamHandler {
	return &ExamHandler{cfg: cfg, repo: repo}
}

// --- EXAMS ---

func (h *ExamHandler) ListExams(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	items, total, err := h.repo.ListExams(r.Context(), schoolID, q, teacherLessonScope(r), page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data ujian.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *ExamHandler) ListAllExams(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	items, err := h.repo.ListAllExams(r.Context(), schoolID, teacherLessonScope(r))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar ujian.")
		return
	}
	response.OK(w, "", items)
}

func (h *ExamHandler) ShowExam(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	exam, err := h.repo.FindExamByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat detail ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak mengakses ujian ini.")
		return
	}

	_, page, perPage := parsePagination(r, 10)
	assigned, total, err := h.repo.ListAssignedQuestions(r.Context(), exam.ID, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal ujian.")
		return
	}
	available, err := h.repo.ListAvailableQuestions(r.Context(), schoolID, exam.ID, exam.LessonID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat bank soal tersedia.")
		return
	}

	response.OK(w, "", map[string]any{
		"exam":                exam,
		"assigned_questions":  assigned,
		"assigned_total":      total,
		"assigned_page":       page,
		"assigned_per_page":   perPage,
		"available_questions": available,
	})
}

func (h *ExamHandler) CreateExam(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	req, errs := parseExamPayload(r)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi ujian gagal.", errs)
		return
	}
	if errMap := h.validateExamRelations(r, schoolID, req.Exam.LessonID, req.ClassroomIDs); len(errMap) > 0 {
		response.ValidationError(w, "Validasi ujian gagal.", errMap)
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, req.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak membuat ujian pada mata pelajaran ini.")
		return
	}
	req.Exam.SchoolID = schoolID

	created, err := h.repo.CreateExam(r.Context(), req.Exam, req.ClassroomIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat ujian.")
		return
	}
	response.Created(w, "Ujian berhasil dibuat.", created)
}

func (h *ExamHandler) UpdateExam(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	existing, err := h.repo.FindExamByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, existing.LessonID) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak mengubah ujian ini.")
		return
	}

	req, errs := parseExamPayload(r)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi ujian gagal.", errs)
		return
	}
	if errMap := h.validateExamRelations(r, schoolID, req.Exam.LessonID, req.ClassroomIDs); len(errMap) > 0 {
		response.ValidationError(w, "Validasi ujian gagal.", errMap)
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, req.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak memindahkan ujian ke mata pelajaran ini.")
		return
	}
	req.Exam.ID = id
	req.Exam.SchoolID = schoolID

	updated, err := h.repo.UpdateExam(r.Context(), req.Exam, req.ClassroomIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui ujian.")
		return
	}
	response.OK(w, "Ujian berhasil diperbarui.", updated)
}

func (h *ExamHandler) DeleteExam(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	existing, err := h.repo.FindExamByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, existing.LessonID) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak menghapus ujian ini.")
		return
	}
	if err := h.repo.DeleteExam(r.Context(), schoolID, id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus ujian.")
		return
	}
	response.OK(w, "Ujian berhasil dihapus.", nil)
}

func (h *ExamHandler) AssignQuestionsRandom(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	exam, err := h.repo.FindExamByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var req struct {
		QuestionCount  int    `json:"question_count"`
		ClassroomID    string `json:"classroom_id"`
		IncludeGeneral bool   `json:"include_general"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	if req.QuestionCount < 1 {
		response.ValidationError(w, "Jumlah soal minimal 1.", map[string]string{"question_count": "Minimal 1 soal."})
		return
	}

	added, err := h.repo.AssignQuestionsRandom(r.Context(), schoolID, exam.ID, exam.LessonID, req.QuestionCount, req.ClassroomID, req.IncludeGeneral)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan soal acak.")
		return
	}
	if added == 0 {
		response.Error(w, http.StatusBadRequest, "Tidak ada soal tersedia di bank soal yang sesuai dengan filter kelas/mapel ini.")
		return
	}
	response.OK(w, fmt.Sprintf("%d soal berhasil ditambahkan secara acak.", added), map[string]int{"added": added})
}

func (h *ExamHandler) AssignQuestionsManual(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}
	exam, err := h.repo.FindExamByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var req struct {
		QuestionIDs []int64 `json:"question_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.QuestionIDs) == 0 {
		response.ValidationError(w, "Pilih minimal 1 soal.", map[string]string{"question_ids": "Pilih minimal 1 soal."})
		return
	}

	added, err := h.repo.AssignQuestionsManual(r.Context(), schoolID, exam.ID, req.QuestionIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menambahkan soal.")
		return
	}
	response.OK(w, fmt.Sprintf("%d soal berhasil ditambahkan.", added), map[string]int{"added": added})
}

func (h *ExamHandler) RemoveQuestion(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	examID, ok1 := parseIDParam(r, "id")
	questionID, ok2 := parseIDParam(r, "questionId")
	if !ok1 || !ok2 {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	exam, err := h.repo.FindExamByID(r.Context(), schoolID, examID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}
	if err := h.repo.RemoveQuestionFromExam(r.Context(), examID, questionID); err != nil {
		response.Error(w, http.StatusNotFound, "Relasi soal tidak ditemukan.")
		return
	}
	response.OK(w, "Soal berhasil dilepas dari ujian.", nil)
}

// --- EXAM SESSIONS & ENROLLMENT ---

func (h *ExamHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	items, total, err := h.repo.ListExamSessions(r.Context(), schoolID, q, teacherLessonScope(r), page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat sesi ujian.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *ExamHandler) ShowSession(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	session, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat sesi ujian.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && session.Exam != nil && !containsInt64(scope, session.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	_, page, perPage := parsePagination(r, 20)
	enrolled, total, err := h.repo.ListEnrolledStudents(r.Context(), session.ID, page, perPage)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat peserta sesi.")
		return
	}

	response.OK(w, "", map[string]any{
		"session":           session,
		"enrolled":          enrolled,
		"enrolled_total":    total,
		"enrolled_page":     page,
		"enrolled_per_page": perPage,
	})
}

func (h *ExamHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title     string `json:"title"`
		ExamID    int64  `json:"exam_id"`
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	start, end, errs := h.validateSessionInput(req.Title, req.ExamID, req.StartTime, req.EndTime)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi sesi ujian gagal.", errs)
		return
	}

	exam, err := h.repo.FindExamByID(r.Context(), schoolID, req.ExamID)
	if err != nil {
		response.ValidationError(w, "Ujian tidak ditemukan.", map[string]string{"exam_id": "Ujian tidak ditemukan."})
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	created, err := h.repo.CreateExamSession(r.Context(), schoolID, req.ExamID, req.Title, start, end)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat sesi ujian.")
		return
	}
	response.Created(w, "Sesi ujian berhasil dibuat.", created)
}

func (h *ExamHandler) UpdateSession(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	existing, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && existing.Exam != nil && !containsInt64(scope, existing.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var req struct {
		Title     string `json:"title"`
		ExamID    int64  `json:"exam_id"`
		StartTime string `json:"start_time"`
		EndTime   string `json:"end_time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}

	start, end, errs := h.validateSessionInput(req.Title, req.ExamID, req.StartTime, req.EndTime)
	if len(errs) > 0 {
		response.ValidationError(w, "Validasi sesi ujian gagal.", errs)
		return
	}

	exam, err := h.repo.FindExamByID(r.Context(), schoolID, req.ExamID)
	if err != nil {
		response.ValidationError(w, "Ujian tidak ditemukan.", map[string]string{"exam_id": "Ujian tidak ditemukan."})
		return
	}
	if scope := teacherLessonScope(r); scope != nil && !containsInt64(scope, exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	updated, err := h.repo.UpdateExamSession(r.Context(), schoolID, id, req.ExamID, req.Title, start, end)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui sesi ujian.")
		return
	}
	response.OK(w, "Sesi ujian berhasil diperbarui.", updated)
}

func (h *ExamHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	existing, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && existing.Exam != nil && !containsInt64(scope, existing.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}
	if err := h.repo.DeleteExamSession(r.Context(), schoolID, id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus sesi ujian.")
		return
	}
	response.OK(w, "Sesi ujian berhasil dihapus.", nil)
}

func (h *ExamHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	existing, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && existing.Exam != nil && !containsInt64(scope, existing.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}
	updated, err := h.repo.ForceRefreshSessionToken(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui token.")
		return
	}
	response.OK(w, "Token sesi berhasil diperbarui.", updated)
}

func (h *ExamHandler) ListEnrollable(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	session, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && session.Exam != nil && !containsInt64(scope, session.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	students, err := h.repo.ListEnrollableStudents(r.Context(), schoolID, session.ExamID, session.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar siswa tersedia.")
		return
	}
	response.OK(w, "", map[string]any{
		"session":  session,
		"students": students,
	})
}

func (h *ExamHandler) StoreEnroll(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID sesi tidak valid.")
		return
	}
	session, err := h.repo.FindExamSessionByID(r.Context(), schoolID, id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && session.Exam != nil && !containsInt64(scope, session.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}

	var req struct {
		StudentIDs []int64 `json:"student_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.StudentIDs) == 0 {
		response.ValidationError(w, "Pilih minimal 1 siswa.", map[string]string{"student_ids": "Pilih minimal 1 siswa."})
		return
	}

	added, err := h.repo.EnrollStudents(r.Context(), schoolID, session.ExamID, session.ID, req.StudentIDs)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mendaftarkan peserta.")
		return
	}
	response.Created(w, fmt.Sprintf("%d peserta berhasil ditambahkan ke sesi.", added), map[string]int{"added": added})
}

func (h *ExamHandler) DestroyEnroll(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	sessionID, ok1 := parseIDParam(r, "id")
	groupID, ok2 := parseIDParam(r, "groupId")
	if !ok1 || !ok2 {
		response.Error(w, http.StatusBadRequest, "ID tidak valid.")
		return
	}
	session, err := h.repo.FindExamSessionByID(r.Context(), schoolID, sessionID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Sesi ujian tidak ditemukan.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && session.Exam != nil && !containsInt64(scope, session.Exam.LessonID) {
		response.Error(w, http.StatusForbidden, "Akses ditolak.")
		return
	}
	if err := h.repo.UnenrollStudent(r.Context(), sessionID, groupID); err != nil {
		response.Error(w, http.StatusNotFound, "Peserta tidak ditemukan pada sesi ini.")
		return
	}
	response.OK(w, "Peserta berhasil dikeluarkan dari sesi.", nil)
}

func (h *ExamHandler) validateExamRelations(r *http.Request, schoolID, lessonID int64, classroomIDs []int64) map[string]string {
	errs := map[string]string{}
	if ok, err := h.repo.ValidateLessonInSchool(r.Context(), schoolID, lessonID); err != nil || !ok {
		errs["lesson_id"] = "Mata pelajaran tidak ditemukan pada sekolah ini."
	}
	if ok, err := h.repo.ValidateClassroomsInSchool(r.Context(), schoolID, classroomIDs); err != nil || !ok {
		errs["classroom_ids"] = "Satu atau lebih kelas tidak ditemukan pada sekolah ini."
	}
	return errs
}

type examPayloadResult struct {
	Exam         *domain.Exam
	ClassroomIDs []int64
}

func parseExamPayload(r *http.Request) (*examPayloadResult, map[string]string) {
	var raw struct {
		Title           string                 `json:"title"`
		LessonID        int64                  `json:"lesson_id"`
		ClassroomIDs    []int64                `json:"classroom_ids"`
		Duration        int                    `json:"duration"`
		Description     string                 `json:"description"`
		RandomQuestion  string                 `json:"random_question"`
		RandomAnswer    string                 `json:"random_answer"`
		ShowAnswer      string                 `json:"show_answer"`
		QuestionWeights domain.QuestionWeights `json:"question_weights"`
	}
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		return nil, map[string]string{"body": "Payload JSON tidak valid."}
	}

	errs := map[string]string{}
	if strings.TrimSpace(raw.Title) == "" {
		errs["title"] = "Judul ujian wajib diisi."
	}
	if raw.LessonID <= 0 {
		errs["lesson_id"] = "Mata pelajaran wajib dipilih."
	}
	if len(raw.ClassroomIDs) == 0 {
		errs["classroom_ids"] = "Pilih minimal 1 kelas."
	}
	if raw.Duration <= 0 {
		errs["duration"] = "Durasi ujian harus lebih dari 0 menit."
	}
	if strings.TrimSpace(raw.Description) == "" {
		errs["description"] = "Deskripsi ujian wajib diisi."
	}

	rq := normalizeYN(raw.RandomQuestion, "Y")
	ra := normalizeYN(raw.RandomAnswer, "Y")
	sa := normalizeYN(raw.ShowAnswer, "N")

	if len(errs) > 0 {
		return nil, errs
	}

	return &examPayloadResult{
		Exam: &domain.Exam{
			Title:           strings.TrimSpace(raw.Title),
			LessonID:        raw.LessonID,
			Duration:        raw.Duration,
			Description:     raw.Description,
			RandomQuestion:  rq,
			RandomAnswer:    ra,
			ShowAnswer:      sa,
			QuestionWeights: raw.QuestionWeights,
		},
		ClassroomIDs: raw.ClassroomIDs,
	}, nil
}

func normalizeYN(val, def string) string {
	v := strings.ToUpper(strings.TrimSpace(val))
	if v == "Y" || v == "N" {
		return v
	}
	return def
}

func (h *ExamHandler) validateSessionInput(title string, examID int64, startRaw, endRaw string) (time.Time, time.Time, map[string]string) {
	errs := map[string]string{}
	if strings.TrimSpace(title) == "" {
		errs["title"] = "Nama sesi wajib diisi."
	}
	if examID <= 0 {
		errs["exam_id"] = "Ujian wajib dipilih."
	}
	start, ok1 := parseFlexibleTime(startRaw, h.cfg.Location)
	if !ok1 {
		errs["start_time"] = "Waktu mulai tidak valid."
	}
	end, ok2 := parseFlexibleTime(endRaw, h.cfg.Location)
	if !ok2 {
		errs["end_time"] = "Waktu selesai tidak valid."
	}
	if ok1 && ok2 && !end.After(start) {
		errs["end_time"] = "Waktu selesai harus setelah waktu mulai."
	}
	return start, end, errs
}

func parseFlexibleTime(raw string, loc *time.Location) (time.Time, bool) {
	t := strings.TrimSpace(raw)
	if t == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, t, loc); err == nil {
			return parsed, true
		}
		if parsed, err := time.Parse(layout, t); err == nil {
			return parsed, true
		}
	}
	_ = strconv.ErrSyntax
	return time.Time{}, false
}
