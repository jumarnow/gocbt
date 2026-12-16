package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"cbt-backend/internal/middleware"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/response"
)

type StudentExamHandler struct {
	repo *repository.StudentExamRepository
}

func NewStudentExamHandler(repo *repository.StudentExamRepository) *StudentExamHandler {
	return &StudentExamHandler{repo: repo}
}

func (h *StudentExamHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	items, err := h.repo.GetDashboard(r.Context(), subject.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar ujian.")
		return
	}
	response.OK(w, "", items)
}

func (h *StudentExamHandler) Confirmation(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	eg, ex, es, qCount, err := h.repo.FindStudentExamContext(r.Context(), subject.ID, examGroupID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfirmasi ujian.")
		return
	}

	grade, err := h.repo.FindOrCreateGrade(r.Context(), ex.ID, es.ID, subject.ID, ex.Duration)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat status ujian.")
		return
	}
	settings, err := h.repo.GetRuntimeSettings(r.Context(), ex.SchoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat pengaturan.")
		return
	}

	if ex.ShowAnswer != "Y" {
		grade.TotalCorrect = nil
		grade.Grade = nil
	}
	es.Token = ""

	response.OK(w, "", map[string]any{
		"exam_group":             eg,
		"exam":                   ex,
		"exam_session":           es,
		"grade":                  grade,
		"questions_count":        qCount,
		"enable_min_time_submit": settings.EnableMinTimeSubmit,
		"min_time_submit":        settings.MinTimeSubmit,
		"enable_auto_block":      settings.EnableAutoBlock,
		"enable_fullscreen":      settings.EnableFullscreen,
	})
}

func (h *StudentExamHandler) StartExam(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload JSON tidak valid.")
		return
	}
	if req.Token == "" {
		response.ValidationError(w, "Token wajib diisi.", map[string]string{"token": "Token wajib diisi."})
		return
	}

	grade, err := h.repo.StartExam(r.Context(), subject.ID, examGroupID, req.Token)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "Data ujian tidak ditemukan.")
		case errors.Is(err, repository.ErrTokenRefreshed):
			response.ValidationError(w, err.Error(), map[string]string{"token": "Token telah kedaluwarsa. Silakan minta token baru ke pengawas."})
		case errors.Is(err, repository.ErrInvalidToken):
			response.ValidationError(w, err.Error(), map[string]string{"token": "Token Ujian tidak valid!"})
		case errors.Is(err, repository.ErrExamBlocked):
			response.Error(w, http.StatusForbidden, "Ujian Anda diblokir karena terdeteksi meninggalkan halaman. Silakan lapor ke Admin/Pengawas.", "EXAM_BLOCKED")
		case errors.Is(err, repository.ErrExamAlreadyEnded):
			response.Error(w, http.StatusConflict, "Ujian sudah selesai.", "EXAM_ENDED")
		case errors.Is(err, repository.ErrExamWindowClosed):
			response.Error(w, http.StatusForbidden, "Sesi ujian belum dimulai atau sudah berakhir.")
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal memulai ujian.")
		}
		return
	}

	enableFullscreen := false
	if subject.SchoolID != nil {
		if settings, sErr := h.repo.GetRuntimeSettings(r.Context(), *subject.SchoolID); sErr == nil && settings != nil {
			enableFullscreen = settings.EnableFullscreen
		}
	}

	response.OK(w, "Ujian dimulai.", map[string]any{
		"grade":             grade,
		"exam_group_id":     examGroupID,
		"enable_fullscreen": enableFullscreen,
	})
}

func (h *StudentExamHandler) Workspace(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	payload, err := h.repo.GetWorkspace(r.Context(), subject.ID, examGroupID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		case errors.Is(err, repository.ErrExamBlocked):
			response.Error(w, http.StatusForbidden, "Ujian Anda diblokir.", "EXAM_BLOCKED")
		case errors.Is(err, repository.ErrExamAlreadyEnded):
			response.Error(w, http.StatusConflict, "Ujian sudah selesai.", "EXAM_ENDED")
		case errors.Is(err, repository.ErrExamNotStarted):
			response.Error(w, http.StatusBadRequest, "Silakan verifikasi token terlebih dahulu.", "EXAM_NOT_STARTED")
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal memuat lembar kerja ujian.")
		}
		return
	}
	response.OK(w, "", payload)
}

func (h *StudentExamHandler) Timer(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	_, ex, es, _, err := h.repo.FindStudentExamContext(r.Context(), subject.ID, examGroupID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Ujian tidak ditemukan.")
		return
	}
	grade, err := h.repo.FindOrCreateGrade(r.Context(), ex.ID, es.ID, subject.ID, ex.Duration)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil waktu.")
		return
	}
	h.repo.TouchPresence(es.ID, subject.ID)

	response.OK(w, "", map[string]any{
		"remaining_ms": grade.Duration,
		"server_time":  time.Now(),
		"is_blocked":   grade.IsBlocked,
		"ended":        grade.EndTime != nil,
	})
}

func (h *StudentExamHandler) SyncDraft(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	var req struct {
		ExamGroupID int64                            `json:"exam_group_id"`
		Duration    *int64                           `json:"duration"`
		Answers     []repository.SubmittedDraftAnswer `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ExamGroupID <= 0 {
		response.Error(w, http.StatusBadRequest, "Payload sinkronisasi tidak valid.")
		return
	}

	syncedCount, alreadyEnded, err := h.repo.SyncDraftAnswers(r.Context(), subject.ID, req.ExamGroupID, req.Duration, req.Answers)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "Data ujian tidak ditemukan.")
		case errors.Is(err, repository.ErrExamBlocked):
			response.Error(w, http.StatusForbidden, "Ujian Anda diblokir.", "EXAM_BLOCKED")
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal menyinkronkan jawaban.")
		}
		return
	}

	response.OK(w, "Tersinkron.", map[string]any{
		"synced_count":  syncedCount,
		"already_ended": alreadyEnded,
	})
}

func (h *StudentExamHandler) LeaveExam(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	var req struct {
		Duration *int64                           `json:"duration"`
		Answers  []repository.SubmittedDraftAnswer `json:"answers"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	leaveCount, isBlocked, err := h.repo.LeaveExam(r.Context(), subject.ID, examGroupID, req.Duration, req.Answers)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Data ujian tidak ditemukan.")
		return
	}

	response.OK(w, "", map[string]any{
		"leave_count": leaveCount,
		"is_blocked":  isBlocked,
	})
}

func (h *StudentExamHandler) EndExam(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	var req struct {
		ExamGroupID int64                            `json:"exam_group_id"`
		Duration    *int64                           `json:"duration"`
		Answers     []repository.SubmittedDraftAnswer `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ExamGroupID <= 0 {
		response.Error(w, http.StatusBadRequest, "Payload selesai ujian tidak valid.")
		return
	}

	summary, err := h.repo.EndExam(r.Context(), subject.ID, req.ExamGroupID, req.Duration, req.Answers)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "Data ujian tidak ditemukan.")
		case errors.Is(err, repository.ErrExamBlocked):
			response.Error(w, http.StatusForbidden, "Ujian Anda diblokir.", "EXAM_BLOCKED")
		case errors.Is(err, repository.ErrExamAlreadyEnded):
			response.OK(w, "Ujian sudah selesai.", map[string]any{"already_ended": true})
		case errors.Is(err, repository.ErrMinSubmitTimeNotMet):
			response.Error(w, http.StatusUnprocessableEntity, err.Error(), "MIN_SUBMIT_TIME")
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal menyelesaikan ujian.")
		}
		return
	}

	response.OK(w, "Ujian berhasil diselesaikan.", map[string]any{
		"exam_group_id": req.ExamGroupID,
		"summary":       summary,
	})
}

func (h *StudentExamHandler) Result(w http.ResponseWriter, r *http.Request) {
	subject := middleware.SubjectFromContext(r.Context())
	examGroupID, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID ujian tidak valid.")
		return
	}

	result, err := h.repo.GetResult(r.Context(), subject.ID, examGroupID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			response.Error(w, http.StatusNotFound, "Data hasil tidak ditemukan.")
		case errors.Is(err, repository.ErrExamNotStarted):
			response.Error(w, http.StatusBadRequest, "Ujian belum diselesaikan.")
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal memuat hasil ujian.")
		}
		return
	}

	response.OK(w, "", result)
}
