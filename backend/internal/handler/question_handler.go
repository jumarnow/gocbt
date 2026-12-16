package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"cbt-backend/internal/domain"
	"cbt-backend/internal/middleware"
	"cbt-backend/internal/repository"
	"cbt-backend/internal/response"
	"cbt-backend/internal/service"
)

type QuestionHandler struct {
	repo      *repository.QuestionRepository
	storage   *service.StorageService
	importSvc *service.QuestionImportService
}

func NewQuestionHandler(
	repo *repository.QuestionRepository,
	storage *service.StorageService,
	importSvc *service.QuestionImportService,
) *QuestionHandler {
	return &QuestionHandler{
		repo:      repo,
		storage:   storage,
		importSvc: importSvc,
	}
}

func teacherLessonScope(r *http.Request) []int64 {
	subject := middleware.SubjectFromContext(r.Context())
	if subject != nil && subject.Role == "guru" {
		if subject.LessonIDs == nil {
			return []int64{}
		}
		return subject.LessonIDs
	}
	return nil
}

func containsInt64(list []int64, target int64) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func (h *QuestionHandler) UploadEditorImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membaca form upload gambar.")
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		response.ValidationError(w, "Gambar wajib diunggah.", map[string]string{"image": "Gambar wajib diunggah."})
		return
	}
	defer func() { _ = file.Close() }()

	bytesData, err := io.ReadAll(io.LimitReader(file, service.MaxImageBytes+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membaca file gambar.")
		return
	}
	filename, err := h.storage.StoreQuestionImageBytes(bytesData)
	if err != nil {
		response.ValidationError(w, err.Error(), map[string]string{"image": err.Error()})
		return
	}

	response.OK(w, "", map[string]string{
		"url": "/storage/questions/" + filename,
	})
}

func (h *QuestionHandler) List(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	q, page, perPage := parsePagination(r, 20)
	var lessonID *int64
	if raw := strings.TrimSpace(r.URL.Query().Get("lesson_id")); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 64); err == nil && parsed > 0 {
			lessonID = &parsed
		}
	}

	items, total, err := h.repo.List(r.Context(), repository.QuestionFilter{
		SchoolID:        schoolID,
		Q:               q,
		LessonID:        lessonID,
		ClassroomFilter: strings.TrimSpace(r.URL.Query().Get("classroom_id")),
		Type:            strings.TrimSpace(r.URL.Query().Get("type")),
		Difficulty:      strings.TrimSpace(r.URL.Query().Get("difficulty")),
		AllowedLessons:  teacherLessonScope(r),
		Page:            page,
		PerPage:         perPage,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat bank soal.")
		return
	}
	response.Paginated(w, items, page, perPage, total)
}

func (h *QuestionHandler) Show(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID soal tidak valid.")
		return
	}
	item, err := h.repo.FindByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && (item.LessonID == nil || !containsInt64(scope, *item.LessonID)) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak mengakses soal mata pelajaran ini.")
		return
	}
	response.OK(w, "", item)
}

func (h *QuestionHandler) Create(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request multipart tidak valid.")
		return
	}

	q, fieldErrs, err := h.bindQuestionForm(r, nil)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi soal gagal.", fieldErrs)
		return
	}
	if errMap := h.validateSchoolRelations(r, schoolID, q.LessonID, q.ClassroomID); len(errMap) > 0 {
		response.ValidationError(w, "Validasi soal gagal.", errMap)
		return
	}
	if scope := teacherLessonScope(r); scope != nil && (q.LessonID == nil || !containsInt64(scope, *q.LessonID)) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak menambahkan soal pada mata pelajaran ini.")
		return
	}
	q.SchoolID = schoolID

	created, err := h.repo.Create(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan soal.")
		return
	}
	response.Created(w, "Soal berhasil ditambahkan ke Bank Soal.", created)
}

func (h *QuestionHandler) Update(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID soal tidak valid.")
		return
	}
	existing, err := h.repo.FindByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal.")
		return
	}
	if scope := teacherLessonScope(r); scope != nil && (existing.LessonID == nil || !containsInt64(scope, *existing.LessonID)) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak mengubah soal ini.")
		return
	}

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request multipart tidak valid.")
		return
	}

	q, fieldErrs, err := h.bindQuestionForm(r, existing)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(fieldErrs) > 0 {
		response.ValidationError(w, "Validasi soal gagal.", fieldErrs)
		return
	}
	if errMap := h.validateSchoolRelations(r, schoolID, q.LessonID, q.ClassroomID); len(errMap) > 0 {
		response.ValidationError(w, "Validasi soal gagal.", errMap)
		return
	}
	if scope := teacherLessonScope(r); scope != nil && (q.LessonID == nil || !containsInt64(scope, *q.LessonID)) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak memindahkan soal ke mata pelajaran ini.")
		return
	}
	q.ID = id
	q.SchoolID = schoolID

	updated, err := h.repo.Update(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui soal.")
		return
	}
	response.OK(w, "Soal berhasil diperbarui.", updated)
}

func (h *QuestionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		response.Error(w, http.StatusBadRequest, "ID soal tidak valid.")
		return
	}
	existing, err := h.repo.FindByID(r.Context(), schoolID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Soal tidak ditemukan.")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal.")
		return
	}
	scope := teacherLessonScope(r)
	if scope != nil && (existing.LessonID == nil || !containsInt64(scope, *existing.LessonID)) {
		response.Error(w, http.StatusForbidden, "Anda tidak berhak menghapus soal ini.")
		return
	}

	if err := h.repo.DeleteByIDs(r.Context(), schoolID, []int64{id}, scope); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus soal.")
		return
	}
	h.deleteQuestionAssets(existing)
	response.OK(w, "Soal berhasil dihapus.", nil)
}

func (h *QuestionHandler) BulkDelete(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
		response.ValidationError(w, "Pilih minimal 1 soal.", map[string]string{"ids": "Pilih minimal 1 soal."})
		return
	}

	scope := teacherLessonScope(r)
	items, err := h.repo.FindByIDs(r.Context(), schoolID, req.IDs, scope)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat soal.")
		return
	}
	if len(items) == 0 {
		response.Error(w, http.StatusNotFound, "Soal tidak ditemukan.")
		return
	}

	if err := h.repo.DeleteByIDs(r.Context(), schoolID, req.IDs, scope); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus soal.")
		return
	}
	for i := range items {
		h.deleteQuestionAssets(&items[i])
	}
	response.OK(w, fmt.Sprintf("%d soal berhasil dihapus.", len(items)), nil)
}

func (h *QuestionHandler) ExportExcelFormat(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	data, err := h.importSvc.GenerateExcelFormat(r.Context(), schoolID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal membuat template Excel soal.")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="format-import-bank-soal.xlsx"`)
	_, _ = w.Write(data)
}

func (h *QuestionHandler) ImportExcel(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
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

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".xlsx") {
		response.ValidationError(w, "Gunakan file .xlsx.", map[string]string{"file": "Format harus .xlsx."})
		return
	}

	result, err := h.importSvc.ImportExcel(r.Context(), schoolID, file, teacherLessonScope(r))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(w, fmt.Sprintf("%d soal berhasil diimport ke Bank Soal.", result.Imported), result)
}

func (h *QuestionHandler) ExportWordFormat(w http.ResponseWriter, r *http.Request) {
	tplPath := filepath.Join(h.storage.TemplatesDir(), "format-import-soal.docx")
	if _, err := os.Stat(tplPath); err != nil {
		response.Error(w, http.StatusNotFound, "Template Word tidak ditemukan.")
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="format-import-soal.docx"`)
	http.ServeFile(w, r, tplPath)
}

func (h *QuestionHandler) ImportWord(w http.ResponseWriter, r *http.Request) {
	schoolID, ok := requireSchoolID(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(15 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membaca form upload.")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		response.ValidationError(w, "File Word (.docx) wajib diunggah.", map[string]string{"file": "File wajib diunggah."})
		return
	}
	defer func() { _ = file.Close() }()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".docx") {
		response.ValidationError(w, "Gunakan file .docx.", map[string]string{"file": "Format harus .docx."})
		return
	}

	raw, err := io.ReadAll(io.LimitReader(file, 15<<20))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal membaca file .docx.")
		return
	}

	result, err := h.importSvc.ImportWord(r.Context(), schoolID, raw, teacherLessonScope(r))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(w, fmt.Sprintf("%d soal berhasil diimport dari Word.", result.Imported), result)
}

func (h *QuestionHandler) validateSchoolRelations(r *http.Request, schoolID int64, lessonID, classroomID *int64) map[string]string {
	errs := map[string]string{}
	if lessonID != nil && *lessonID > 0 {
		ok, err := h.repo.LessonBelongsToSchool(r.Context(), schoolID, *lessonID)
		if err != nil || !ok {
			errs["lesson_id"] = "Mata pelajaran tidak ditemukan pada sekolah ini."
		}
	}
	if classroomID != nil && *classroomID > 0 {
		ok, err := h.repo.ClassroomBelongsToSchool(r.Context(), schoolID, *classroomID)
		if err != nil || !ok {
			errs["classroom_id"] = "Kelas tidak ditemukan pada sekolah ini."
		}
	}
	return errs
}

func (h *QuestionHandler) bindQuestionForm(r *http.Request, existing *domain.Question) (*domain.Question, map[string]string, error) {
	errs := map[string]string{}

	lessonID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("lesson_id")), 10, 64)
	if err != nil || lessonID <= 0 {
		errs["lesson_id"] = "Mata pelajaran wajib dipilih."
	}

	var classroomID *int64
	if rawC := strings.TrimSpace(r.FormValue("classroom_id")); rawC != "" {
		if cid, err := strconv.ParseInt(rawC, 10, 64); err == nil && cid > 0 {
			classroomID = &cid
		}
	}

	qType := strings.ToLower(strings.TrimSpace(r.FormValue("type")))
	switch qType {
	case "pg", "pg_kompleks", "benar_salah", "menjodohkan", "isian", "uraian":
	default:
		errs["type"] = "Tipe soal tidak valid."
	}

	var difficulty *string
	if rawD := strings.ToLower(strings.TrimSpace(r.FormValue("difficulty"))); rawD != "" {
		switch rawD {
		case "mudah", "sedang", "sulit":
			difficulty = &rawD
		default:
			errs["difficulty"] = "Tingkat kesulitan harus mudah, sedang, atau sulit."
		}
	}

	rawQuestion := strings.TrimSpace(r.FormValue("question"))
	if rawQuestion == "" {
		errs["question"] = "Teks soal wajib diisi."
	}

	var answerRaw json.RawMessage = json.RawMessage(`[]`)
	if rawAns := strings.TrimSpace(r.FormValue("answer")); rawAns != "" {
		if json.Valid([]byte(rawAns)) {
			answerRaw = json.RawMessage(rawAns)
		} else {
			b, _ := json.Marshal([]string{rawAns})
			answerRaw = b
		}
	}

	if len(errs) > 0 {
		return nil, errs, nil
	}

	processedHTML, err := h.storage.ProcessInlineHTMLImages(rawQuestion)
	if err != nil {
		return nil, map[string]string{"question": err.Error()}, nil
	}

	var mainImg *string
	if existing != nil {
		mainImg = existing.Image
	}
	if r.FormValue("remove_image") == "true" || r.FormValue("remove_image") == "1" {
		if mainImg != nil {
			h.storage.DeleteQuestionImage(mainImg)
			mainImg = nil
		}
	}
	if imgFile, _, err := r.FormFile("image"); err == nil {
		defer func() { _ = imgFile.Close() }()
		b, _ := io.ReadAll(io.LimitReader(imgFile, service.MaxImageBytes+1))
		fname, imgErr := h.storage.StoreQuestionImageBytes(b)
		if imgErr != nil {
			return nil, map[string]string{"image": imgErr.Error()}, nil
		}
		if mainImg != nil {
			h.storage.DeleteQuestionImage(mainImg)
		}
		mainImg = &fname
	}

	var optImgs [5]*string
	if existing != nil {
		optImgs = [5]*string{
			existing.Option1Image, existing.Option2Image, existing.Option3Image,
			existing.Option4Image, existing.Option5Image,
		}
	}
	for i := 0; i < 5; i++ {
		num := i + 1
		field := fmt.Sprintf("option_%d_image", num)
		removeFlag := fmt.Sprintf("remove_option_%d_image", num)
		if r.FormValue(removeFlag) == "true" || r.FormValue(removeFlag) == "1" {
			if optImgs[i] != nil {
				h.storage.DeleteQuestionImage(optImgs[i])
				optImgs[i] = nil
			}
		}
		if f, _, err := r.FormFile(field); err == nil {
			defer func() { _ = f.Close() }()
			b, _ := io.ReadAll(io.LimitReader(f, service.MaxImageBytes+1))
			fname, imgErr := h.storage.StoreQuestionImageBytes(b)
			if imgErr != nil {
				return nil, map[string]string{field: imgErr.Error()}, nil
			}
			if optImgs[i] != nil {
				h.storage.DeleteQuestionImage(optImgs[i])
			}
			optImgs[i] = &fname
		}
	}

	return &domain.Question{
		LessonID:     &lessonID,
		ClassroomID:  classroomID,
		Type:         qType,
		Difficulty:   difficulty,
		Kompetensi:   nullableText(r.FormValue("kompetensi")),
		Question:     processedHTML,
		Image:        mainImg,
		Option1:      nullableText(r.FormValue("option_1")),
		Option1Image: optImgs[0],
		Option2:      nullableText(r.FormValue("option_2")),
		Option2Image: optImgs[1],
		Option3:      nullableText(r.FormValue("option_3")),
		Option3Image: optImgs[2],
		Option4:      nullableText(r.FormValue("option_4")),
		Option4Image: optImgs[3],
		Option5:      nullableText(r.FormValue("option_5")),
		Option5Image: optImgs[4],
		Answer:       answerRaw,
	}, nil, nil
}

func (h *QuestionHandler) deleteQuestionAssets(q *domain.Question) {
	if q == nil {
		return
	}
	h.storage.DeleteQuestionImage(q.Image)
	h.storage.DeleteQuestionImage(q.Option1Image)
	h.storage.DeleteQuestionImage(q.Option2Image)
	h.storage.DeleteQuestionImage(q.Option3Image)
	h.storage.DeleteQuestionImage(q.Option4Image)
	h.storage.DeleteQuestionImage(q.Option5Image)
}

func nullableText(raw string) *string {
	t := strings.TrimSpace(raw)
	if t == "" {
		return nil
	}
	return &t
}
