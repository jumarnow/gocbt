package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/grading"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTokenRefreshed     = errors.New("token telah kedaluwarsa, silakan minta token baru ke pengawas")
	ErrInvalidToken       = errors.New("token ujian tidak valid")
	ErrExamBlocked        = errors.New("ujian anda diblokir karena terdeteksi meninggalkan halaman")
	ErrExamAlreadyEnded   = errors.New("ujian sudah selesai")
	ErrExamNotStarted     = errors.New("ujian belum dimulai")
	ErrExamWindowClosed   = errors.New("sesi ujian belum dibuka atau sudah berakhir")
	ErrMinSubmitTimeNotMet = errors.New("belum mencapai waktu minimal pengerjaan")
)

type SubmittedDraftAnswer struct {
	QuestionID int64 `json:"question_id"`
	Answer     any   `json:"answer"`
}

type StudentExamRepository struct {
	pool     *pgxpool.Pool
	examRepo *ExamRepository
	cache    cache.Store
}

func NewStudentExamRepository(pool *pgxpool.Pool, examRepo *ExamRepository, cacheStore cache.Store) *StudentExamRepository {
	return &StudentExamRepository{
		pool:     pool,
		examRepo: examRepo,
		cache:    cacheStore,
	}
}

func PresenceCacheKey(sessionID, studentID int64) string {
	return fmt.Sprintf("presence:%d:%d", sessionID, studentID)
}

func (r *StudentExamRepository) TouchPresence(sessionID, studentID int64) {
	r.cache.Set(PresenceCacheKey(sessionID, studentID), time.Now().Unix(), 90*time.Second)
}

func (r *StudentExamRepository) GetRuntimeSettings(ctx context.Context, schoolID int64) (*domain.Setting, error) {
	var st domain.Setting
	err := r.pool.QueryRow(ctx, `
		SELECT id, school_id, app_name, app_logo, enable_min_time_submit, min_time_submit,
		       enable_auto_block, enable_fullscreen, enable_auto_refresh_token, auto_refresh_token_time
		FROM settings
		WHERE school_id = $1
		LIMIT 1
	`, schoolID).Scan(
		&st.ID, &st.SchoolID, &st.AppName, &st.AppLogo, &st.EnableMinTimeSubmit, &st.MinTimeSubmit,
		&st.EnableAutoBlock, &st.EnableFullscreen, &st.EnableAutoRefreshToken, &st.AutoRefreshTokenTime,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return &domain.Setting{SchoolID: schoolID, AppName: "YUME CBT", AutoRefreshTokenTime: 15}, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *StudentExamRepository) GetDashboard(ctx context.Context, studentID int64) ([]domain.StudentDashboardItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT eg.id, eg.exam_id, eg.exam_session_id, eg.student_id, eg.created_at, eg.updated_at,
		       e.id, e.title, e.lesson_id, e.duration, e.description, e.random_question, e.random_answer, e.show_answer, e.question_weights,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = e.id) AS q_count,
		       l.id, l.title,
		       es.id, es.exam_id, es.title, COALESCE(es.token, ''), es.start_time, es.end_time
		FROM exam_groups eg
		JOIN exams e ON e.id = eg.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		JOIN exam_sessions es ON es.id = eg.exam_session_id
		WHERE eg.student_id = $1
		ORDER BY es.start_time DESC, eg.id DESC
	`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type rawRow struct {
		eg domain.ExamGroup
		ex domain.Exam
		es domain.ExamSession
	}
	var list []rawRow
	for rows.Next() {
		var item rawRow
		var l domain.Lesson
		var weightsRaw []byte
		if err := rows.Scan(
			&item.eg.ID, &item.eg.ExamID, &item.eg.ExamSessionID, &item.eg.StudentID, &item.eg.CreatedAt, &item.eg.UpdatedAt,
			&item.ex.ID, &item.ex.Title, &item.ex.LessonID, &item.ex.Duration, &item.ex.Description,
			&item.ex.RandomQuestion, &item.ex.RandomAnswer, &item.ex.ShowAnswer, &weightsRaw,
			&item.ex.QuestionsCount,
			&l.ID, &l.Title,
			&item.es.ID, &item.es.ExamID, &item.es.Title, &item.es.Token, &item.es.StartTime, &item.es.EndTime,
		); err != nil {
			return nil, err
		}
		item.ex.Lesson = &l
		if len(weightsRaw) > 0 {
			_ = json.Unmarshal(weightsRaw, &item.ex.QuestionWeights)
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// Preload manual answer stats for this student
	type manualStat struct {
		total   int
		pending int
	}
	statsMap := map[string]manualStat{}
	statRows, err := r.pool.Query(ctx, `
		SELECT a.exam_id, a.exam_session_id,
		       COUNT(*) AS total_manual,
		       SUM(CASE WHEN a.is_graded = 'N' THEN 1 ELSE 0 END) AS pending_manual
		FROM answers a
		JOIN questions q ON q.id = a.question_id
		WHERE a.student_id = $1 AND q.type IN ('isian', 'uraian')
		GROUP BY a.exam_id, a.exam_session_id
	`, studentID)
	if err == nil {
		for statRows.Next() {
			var eid, sid int64
			var tot, pend int
			if err := statRows.Scan(&eid, &sid, &tot, &pend); err == nil {
				statsMap[fmt.Sprintf("%d_%d", eid, sid)] = manualStat{total: tot, pending: pend}
			}
		}
		statRows.Close()
	}

	out := make([]domain.StudentDashboardItem, 0, len(list))
	for _, item := range list {
		grade, err := r.FindOrCreateGrade(ctx, item.ex.ID, item.es.ID, studentID, item.ex.Duration)
		if err != nil {
			return nil, err
		}
		if item.ex.ShowAnswer != "Y" {
			grade.TotalCorrect = nil
			grade.Grade = nil
		}
		// Never expose session token to student dashboard
		item.es.Token = ""

		st := statsMap[fmt.Sprintf("%d_%d", item.ex.ID, item.es.ID)]
		out = append(out, domain.StudentDashboardItem{
			ExamGroup:          item.eg,
			Exam:               item.ex,
			ExamSession:        item.es,
			Grade:              *grade,
			ManualTotalCount:   st.total,
			ManualPendingCount: st.pending,
		})
	}
	return out, nil
}

func (r *StudentExamRepository) FindStudentExamContext(ctx context.Context, studentID, examGroupID int64) (*domain.ExamGroup, *domain.Exam, *domain.ExamSession, int, error) {
	var eg domain.ExamGroup
	var ex domain.Exam
	var l domain.Lesson
	var es domain.ExamSession
	var weightsRaw []byte
	var qCount int

	err := r.pool.QueryRow(ctx, `
		SELECT eg.id, eg.exam_id, eg.exam_session_id, eg.student_id, eg.created_at, eg.updated_at,
		       e.id, e.school_id, e.title, e.lesson_id, e.duration, e.description, e.random_question, e.random_answer, e.show_answer, e.question_weights,
		       l.id, l.title,
		       es.id, es.school_id, es.exam_id, es.title, COALESCE(es.token, ''), es.token_last_refreshed_at, es.start_time, es.end_time, es.updated_at,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = e.id) AS q_count
		FROM exam_groups eg
		JOIN exams e ON e.id = eg.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		JOIN exam_sessions es ON es.id = eg.exam_session_id
		WHERE eg.id = $1 AND eg.student_id = $2
		LIMIT 1
	`, examGroupID, studentID).Scan(
		&eg.ID, &eg.ExamID, &eg.ExamSessionID, &eg.StudentID, &eg.CreatedAt, &eg.UpdatedAt,
		&ex.ID, &ex.SchoolID, &ex.Title, &ex.LessonID, &ex.Duration, &ex.Description, &ex.RandomQuestion, &ex.RandomAnswer, &ex.ShowAnswer, &weightsRaw,
		&l.ID, &l.Title,
		&es.ID, &es.SchoolID, &es.ExamID, &es.Title, &es.Token, &es.TokenLastRefreshedAt, &es.StartTime, &es.EndTime, &es.UpdatedAt,
		&qCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil, 0, ErrNotFound
	}
	if err != nil {
		return nil, nil, nil, 0, err
	}
	ex.Lesson = &l
	ex.QuestionsCount = int64(qCount)
	if len(weightsRaw) > 0 {
		_ = json.Unmarshal(weightsRaw, &ex.QuestionWeights)
	}
	if len(ex.QuestionWeights) == 0 {
		ex.QuestionWeights = DefaultWeights()
	}
	return &eg, &ex, &es, qCount, nil
}

func (r *StudentExamRepository) FindOrCreateGrade(ctx context.Context, examID, sessionID, studentID int64, examDurationMin int) (*domain.Grade, error) {
	var g domain.Grade
	var totalCorrect int
	var gradeVal float64
	err := r.pool.QueryRow(ctx, `
		SELECT id, exam_id, exam_session_id, student_id, duration, start_time, end_time,
		       total_correct, grade, leave_count, is_blocked, created_at, updated_at
		FROM grades
		WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3
		LIMIT 1
	`, examID, sessionID, studentID).Scan(
		&g.ID, &g.ExamID, &g.ExamSessionID, &g.StudentID, &g.Duration, &g.StartTime, &g.EndTime,
		&totalCorrect, &gradeVal, &g.LeaveCount, &g.IsBlocked, &g.CreatedAt, &g.UpdatedAt,
	)
	if err == nil {
		g.TotalCorrect = &totalCorrect
		g.Grade = &gradeVal
		return &g, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	defaultMs := int64(examDurationMin) * 60000
	err = r.pool.QueryRow(ctx, `
		INSERT INTO grades (exam_id, exam_session_id, student_id, duration, total_correct, grade)
		VALUES ($1, $2, $3, $4, 0, 0)
		RETURNING id, exam_id, exam_session_id, student_id, duration, start_time, end_time,
		          total_correct, grade, leave_count, is_blocked, created_at, updated_at
	`, examID, sessionID, studentID, defaultMs).Scan(
		&g.ID, &g.ExamID, &g.ExamSessionID, &g.StudentID, &g.Duration, &g.StartTime, &g.EndTime,
		&totalCorrect, &gradeVal, &g.LeaveCount, &g.IsBlocked, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	g.TotalCorrect = &totalCorrect
	g.Grade = &gradeVal
	return &g, nil
}

func (r *StudentExamRepository) StartExam(ctx context.Context, studentID, examGroupID int64, tokenInput string) (*domain.Grade, error) {
	eg, ex, es, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return nil, err
	}

	// Lazy refresh check before validating token
	refreshed, err := r.examRepo.RefreshSessionTokenIfNeeded(ctx, es)
	if err != nil {
		return nil, err
	}
	if refreshed {
		return nil, ErrTokenRefreshed
	}

	if strings.ToUpper(strings.TrimSpace(tokenInput)) != strings.ToUpper(strings.TrimSpace(es.Token)) {
		return nil, ErrInvalidToken
	}

	grade, err := r.FindOrCreateGrade(ctx, ex.ID, es.ID, studentID, ex.Duration)
	if err != nil {
		return nil, err
	}
	if grade.IsBlocked {
		return nil, ErrExamBlocked
	}
	if grade.EndTime != nil {
		return nil, ErrExamAlreadyEnded
	}

	now := time.Now()
	if grade.StartTime == nil {
		if now.Before(es.StartTime) || now.After(es.EndTime) {
			return nil, ErrExamWindowClosed
		}
	} else {
		// Resuming an already-started exam
		r.TouchPresence(es.ID, studentID)
		return grade, nil
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedStart *time.Time
	var lockedBlocked bool
	var lockedEnd *time.Time
	err = tx.QueryRow(ctx, `
		SELECT start_time, end_time, is_blocked
		FROM grades
		WHERE id = $1
		FOR UPDATE
	`, grade.ID).Scan(&lockedStart, &lockedEnd, &lockedBlocked)
	if err != nil {
		return nil, err
	}
	if lockedBlocked {
		return nil, ErrExamBlocked
	}
	if lockedEnd != nil {
		return nil, ErrExamAlreadyEnded
	}
	if lockedStart != nil {
		_ = tx.Commit(ctx)
		r.TouchPresence(es.ID, studentID)
		return grade, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE grades SET start_time = NOW(), updated_at = NOW() WHERE id = $1`, grade.ID); err != nil {
		return nil, err
	}

	orderSQL := "ORDER BY q.id DESC"
	if ex.RandomQuestion == "Y" {
		orderSQL = "ORDER BY RANDOM()"
	}

	qRows, err := tx.Query(ctx, fmt.Sprintf(`
		SELECT q.id, q.option_3, q.option_4, q.option_5
		FROM exam_questions eq
		JOIN questions q ON q.id = eq.question_id
		WHERE eq.exam_id = $1
		%s
	`, orderSQL), ex.ID)
	if err != nil {
		return nil, err
	}
	type qOpt struct {
		id         int64
		o3, o4, o5 *string
	}
	var questions []qOpt
	for qRows.Next() {
		var item qOpt
		if err := qRows.Scan(&item.id, &item.o3, &item.o4, &item.o5); err != nil {
			qRows.Close()
			return nil, err
		}
		questions = append(questions, item)
	}
	qRows.Close()
	if err := qRows.Err(); err != nil {
		return nil, err
	}

	// Check existing answers to remain idempotent
	existingMap := map[int64]int64{}
	exRows, err := tx.Query(ctx, `
		SELECT id, question_id FROM answers
		WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3
	`, eg.ExamID, eg.ExamSessionID, studentID)
	if err == nil {
		for exRows.Next() {
			var aid, qid int64
			if err := exRows.Scan(&aid, &qid); err == nil {
				existingMap[qid] = aid
			}
		}
		exRows.Close()
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	var copyRows [][]any
	for idx, q := range questions {
		qOrder := idx + 1
		if existingID, exists := existingMap[q.id]; exists {
			if _, err := tx.Exec(ctx, `UPDATE answers SET question_order = $1, updated_at = NOW() WHERE id = $2`, qOrder, existingID); err != nil {
				return nil, err
			}
			continue
		}

		opts := []int{1, 2}
		if q.o3 != nil && strings.TrimSpace(*q.o3) != "" {
			opts = append(opts, 3)
		}
		if q.o4 != nil && strings.TrimSpace(*q.o4) != "" {
			opts = append(opts, 4)
		}
		if q.o5 != nil && strings.TrimSpace(*q.o5) != "" {
			opts = append(opts, 5)
		}
		if ex.RandomAnswer == "Y" {
			rng.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		}
		optStrs := make([]string, len(opts))
		for i, o := range opts {
			optStrs[i] = strconv.Itoa(o)
		}

		copyRows = append(copyRows, []any{
			eg.ExamID, eg.ExamSessionID, q.id, studentID,
			qOrder, strings.Join(optStrs, ","), "", "N", "N", now, now,
		})
	}

	if len(copyRows) > 0 {
		_, err := tx.CopyFrom(
			ctx,
			pgx.Identifier{"answers"},
			[]string{"exam_id", "exam_session_id", "question_id", "student_id", "question_order", "answer_order", "answer", "is_correct", "is_graded", "created_at", "updated_at"},
			pgx.CopyFromRows(copyRows),
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	r.TouchPresence(es.ID, studentID)
	return r.FindOrCreateGrade(ctx, ex.ID, es.ID, studentID, ex.Duration)
}

func (r *StudentExamRepository) GetWorkspace(ctx context.Context, studentID, examGroupID int64) (map[string]any, error) {
	eg, ex, es, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return nil, err
	}
	grade, err := r.FindOrCreateGrade(ctx, ex.ID, es.ID, studentID, ex.Duration)
	if err != nil {
		return nil, err
	}
	if grade.IsBlocked {
		return nil, ErrExamBlocked
	}
	if grade.EndTime != nil {
		return nil, ErrExamAlreadyEnded
	}
	if grade.StartTime == nil {
		return nil, ErrExamNotStarted
	}

	settings, err := r.GetRuntimeSettings(ctx, ex.SchoolID)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.question_id, a.question_order, a.answer_order, COALESCE(a.answer, ''),
		       q.type, q.question, q.image,
		       q.option_1, q.option_1_image,
		       q.option_2, q.option_2_image,
		       q.option_3, q.option_3_image,
		       q.option_4, q.option_4_image,
		       q.option_5, q.option_5_image,
		       q.answer
		FROM answers a
		JOIN questions q ON q.id = a.question_id
		WHERE a.exam_id = $1 AND a.exam_session_id = $2 AND a.student_id = $3
		ORDER BY a.question_order ASC
	`, eg.ExamID, eg.ExamSessionID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rng := rand.New(rand.NewSource(studentID + ex.ID*31))
	questions := make([]domain.WorkspaceQuestion, 0)
	for rows.Next() {
		var wq domain.WorkspaceQuestion
		var orderCSV, rawStudentAns string
		var o1, o1i, o2, o2i, o3, o3i, o4, o4i, o5, o5i *string
		var rawKey []byte

		if err := rows.Scan(
			&wq.AnswerID, &wq.QuestionID, &wq.QuestionOrder, &orderCSV, &rawStudentAns,
			&wq.Type, &wq.Question, &wq.Image,
			&o1, &o1i, &o2, &o2i, &o3, &o3i, &o4, &o4i, &o5, &o5i,
			&rawKey,
		); err != nil {
			return nil, err
		}

		// Parse answer_order
		for _, part := range strings.Split(orderCSV, ",") {
			if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && n >= 1 && n <= 5 {
				wq.AnswerOrder = append(wq.AnswerOrder, n)
			}
		}

		optTexts := [6]*string{nil, o1, o2, o3, o4, o5}
		optImgs := [6]*string{nil, o1i, o2i, o3i, o4i, o5i}
		for _, idx := range wq.AnswerOrder {
			if (optTexts[idx] != nil && strings.TrimSpace(*optTexts[idx]) != "") || optImgs[idx] != nil {
				wq.Options = append(wq.Options, domain.WorkspaceOption{
					Index: idx,
					Text:  optTexts[idx],
					Image: optImgs[idx],
				})
			}
		}

		// For matching questions (menjodohkan), extract premises and shuffled responses without pairing keys
		if wq.Type == "menjodohkan" {
			var pairs []domain.MatchingPair
			if norm := grading.NormalizeJSONValue(json.RawMessage(rawKey)); norm != nil {
				b, _ := json.Marshal(norm)
				_ = json.Unmarshal(b, &pairs)
			}
			for _, p := range pairs {
				wq.Premises = append(wq.Premises, p.Premis)
				wq.Responses = append(wq.Responses, p.Respon)
			}
			if len(wq.Responses) > 1 {
				rng.Shuffle(len(wq.Responses), func(i, j int) {
					wq.Responses[i], wq.Responses[j] = wq.Responses[j], wq.Responses[i]
				})
			}
		}

		if strings.TrimSpace(rawStudentAns) != "" {
			if json.Valid([]byte(rawStudentAns)) {
				wq.StudentAnswer = json.RawMessage(rawStudentAns)
			} else {
				b, _ := json.Marshal(rawStudentAns)
				wq.StudentAnswer = json.RawMessage(b)
			}
		} else {
			wq.StudentAnswer = json.RawMessage(`null`)
		}

		questions = append(questions, wq)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	r.TouchPresence(es.ID, studentID)
	es.Token = ""

	return map[string]any{
		"exam_group":             eg,
		"exam":                   ex,
		"exam_session":           es,
		"grade":                  grade,
		"remaining_ms":           grade.Duration,
		"server_time":            time.Now(),
		"enable_min_time_submit": settings.EnableMinTimeSubmit,
		"min_time_submit":        settings.MinTimeSubmit,
		"enable_auto_block":      settings.EnableAutoBlock,
		"enable_fullscreen":      settings.EnableFullscreen,
		"questions":              questions,
	}, nil
}

func (r *StudentExamRepository) SyncDraftAnswers(
	ctx context.Context,
	studentID, examGroupID int64,
	durationMs *int64,
	submitted []SubmittedDraftAnswer,
) (syncedCount int, alreadyEnded bool, err error) {
	eg, _, es, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return 0, false, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var gradeID int64
	var isBlocked bool
	var endTime *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, is_blocked, end_time
		FROM grades
		WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3
		FOR UPDATE
	`, eg.ExamID, eg.ExamSessionID, studentID).Scan(&gradeID, &isBlocked, &endTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrNotFound
	}
	if err != nil {
		return 0, false, err
	}
	if isBlocked {
		return 0, false, ErrExamBlocked
	}
	if endTime != nil {
		return 0, true, nil
	}

	if durationMs != nil {
		d := *durationMs
		if d < 0 {
			d = 0
		}
		if _, err := tx.Exec(ctx, `UPDATE grades SET duration = $1, updated_at = NOW() WHERE id = $2`, d, gradeID); err != nil {
			return 0, false, err
		}
	}

	syncedCount, err = r.applySubmittedAnswersTx(ctx, tx, eg.ExamID, eg.ExamSessionID, studentID, submitted)
	if err != nil {
		return 0, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	r.TouchPresence(es.ID, studentID)
	return syncedCount, false, nil
}

func (r *StudentExamRepository) LeaveExam(
	ctx context.Context,
	studentID, examGroupID int64,
	durationMs *int64,
	submitted []SubmittedDraftAnswer,
) (leaveCount int, isBlocked bool, err error) {
	eg, ex, _, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return 0, false, err
	}
	settings, err := r.GetRuntimeSettings(ctx, ex.SchoolID)
	if err != nil {
		return 0, false, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var gradeID int64
	var wasBlocked bool
	var endTime *time.Time
	var curLeave int
	err = tx.QueryRow(ctx, `
		SELECT id, is_blocked, end_time, leave_count
		FROM grades
		WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3
		FOR UPDATE
	`, eg.ExamID, eg.ExamSessionID, studentID).Scan(&gradeID, &wasBlocked, &endTime, &curLeave)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrNotFound
	}
	if err != nil {
		return 0, false, err
	}
	if endTime != nil {
		return curLeave, wasBlocked, nil
	}

	if !wasBlocked {
		if len(submitted) > 0 {
			if _, err := r.applySubmittedAnswersTx(ctx, tx, eg.ExamID, eg.ExamSessionID, studentID, submitted); err != nil {
				return 0, false, err
			}
		}
		if durationMs != nil {
			d := *durationMs
			if d < 0 {
				d = 0
			}
			if _, err := tx.Exec(ctx, `UPDATE grades SET duration = $1 WHERE id = $2`, d, gradeID); err != nil {
				return 0, false, err
			}
		}
	}

	newLeave := curLeave + 1
	newBlocked := wasBlocked || settings.EnableAutoBlock

	if _, err := tx.Exec(ctx, `
		UPDATE grades
		SET leave_count = $1, is_blocked = $2, updated_at = NOW()
		WHERE id = $3
	`, newLeave, newBlocked, gradeID); err != nil {
		return 0, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	return newLeave, newBlocked, nil
}

func (r *StudentExamRepository) EndExam(
	ctx context.Context,
	studentID, examGroupID int64,
	durationMs *int64,
	submitted []SubmittedDraftAnswer,
) (*domain.GradeSummary, error) {
	eg, ex, _, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return nil, err
	}
	settings, err := r.GetRuntimeSettings(ctx, ex.SchoolID)
	if err != nil {
		return nil, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var gradeID int64
	var isBlocked bool
	var startTime, endTime *time.Time
	var curDuration int64
	err = tx.QueryRow(ctx, `
		SELECT id, is_blocked, start_time, end_time, duration
		FROM grades
		WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3
		FOR UPDATE
	`, eg.ExamID, eg.ExamSessionID, studentID).Scan(&gradeID, &isBlocked, &startTime, &endTime, &curDuration)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if isBlocked {
		return nil, ErrExamBlocked
	}
	if endTime != nil {
		return nil, ErrExamAlreadyEnded
	}

	if settings.EnableMinTimeSubmit && settings.MinTimeSubmit > 0 && startTime != nil {
		elapsed := time.Since(*startTime)
		if elapsed < time.Duration(settings.MinTimeSubmit)*time.Minute {
			return nil, fmt.Errorf("%w: minimal %d menit setelah mulai ujian", ErrMinSubmitTimeNotMet, settings.MinTimeSubmit)
		}
	}

	if len(submitted) > 0 {
		if _, err := r.applySubmittedAnswersTx(ctx, tx, eg.ExamID, eg.ExamSessionID, studentID, submitted); err != nil {
			return nil, err
		}
	}

	answers, err := r.loadStudentAnswersWithQuestionsTx(ctx, tx, eg.ExamID, eg.ExamSessionID, studentID)
	if err != nil {
		return nil, err
	}

	summary := grading.CalculateGradeSummaryWithBreakdown(ex.QuestionWeights, answers)
	finalDuration := curDuration
	if durationMs != nil && *durationMs >= 0 {
		finalDuration = *durationMs
	}

	if _, err := tx.Exec(ctx, `
		UPDATE grades
		SET duration = $1, end_time = NOW(), total_correct = $2, grade = $3, updated_at = NOW()
		WHERE id = $4
	`, finalDuration, summary.TotalCorrect, summary.Grade, gradeID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &summary, nil
}

func (r *StudentExamRepository) GetResult(ctx context.Context, studentID, examGroupID int64) (map[string]any, error) {
	eg, ex, es, _, err := r.FindStudentExamContext(ctx, studentID, examGroupID)
	if err != nil {
		return nil, err
	}
	grade, err := r.FindOrCreateGrade(ctx, ex.ID, es.ID, studentID, ex.Duration)
	if err != nil {
		return nil, err
	}
	if grade.EndTime == nil {
		return nil, ErrExamNotStarted
	}

	answers, err := r.SyncAndLoadStudentAnswers(ctx, ex, studentID, es.ID)
	if err != nil {
		return nil, err
	}

	summary := grading.CalculateGradeSummaryWithBreakdown(ex.QuestionWeights, answers)

	showResult := ex.ShowAnswer == "Y"
	type manualRow struct {
		ID            int64    `json:"id"`
		QuestionOrder int      `json:"question_order"`
		Type          string   `json:"type"`
		Question      string   `json:"question"`
		Image         *string  `json:"image"`
		StudentAnswer string   `json:"student_answer"`
		IsGraded      bool     `json:"is_graded"`
		ManualScore   *float64 `json:"manual_score"`
		IsCorrect     *bool    `json:"is_correct"`
	}

	manualAnswers := make([]manualRow, 0)
	pendingManualCount := 0
	for _, ans := range answers {
		if ans.Question != nil && (ans.Question.Type == "isian" || ans.Question.Type == "uraian") {
			if ans.IsGraded != "Y" {
				pendingManualCount++
			}
			var mScore *float64
			var isCorr *bool
			if showResult && ans.IsGraded == "Y" {
				mScore = ans.ManualScore
				b := ans.IsCorrect == "Y"
				isCorr = &b
			}
			manualAnswers = append(manualAnswers, manualRow{
				ID:            ans.ID,
				QuestionOrder: ans.QuestionOrder,
				Type:          ans.Question.Type,
				Question:      ans.Question.Question,
				Image:         ans.Question.Image,
				StudentAnswer: ans.Answer,
				IsGraded:      ans.IsGraded == "Y",
				ManualScore:   mScore,
				IsCorrect:     isCorr,
			})
		}
	}

	if !showResult {
		grade.TotalCorrect = nil
		grade.Grade = nil
	}
	es.Token = ""

	breakdown := []domain.TypeBreakdownItem{}
	if showResult {
		breakdown = summary.Breakdown
	}

	return map[string]any{
		"exam_group":                     eg,
		"exam":                           ex,
		"exam_session":                   es,
		"grade":                          grade,
		"has_manual_questions":           len(manualAnswers) > 0,
		"has_pending_manual_scoring":     pendingManualCount > 0,
		"manual_total_count":             len(manualAnswers),
		"manual_pending_count":           pendingManualCount,
		"manual_answers":                 manualAnswers,
		"type_breakdown":                 breakdown,
	}, nil
}

func (r *StudentExamRepository) SyncAndLoadStudentAnswers(ctx context.Context, ex *domain.Exam, studentID, sessionID int64) ([]domain.Answer, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	answers, err := r.loadStudentAnswersWithQuestionsTx(ctx, tx, ex.ID, sessionID, studentID)
	if err != nil {
		return nil, err
	}

	type updateItem struct {
		id        int64
		isCorrect string
	}
	var toUpdate []updateItem
	for i := range answers {
		a := &answers[i]
		if a.IsGraded == "Y" || a.Question == nil || !grading.IsAutomaticallyGradable(a.Question.Type) {
			continue
		}
		evaluated := grading.EvaluateAnswer(a.Question.Type, a.Question.Answer, a.Answer)
		if a.IsCorrect != evaluated {
			a.IsCorrect = evaluated
			toUpdate = append(toUpdate, updateItem{id: a.ID, isCorrect: evaluated})
		}
	}

	if len(toUpdate) > 0 {
		for _, u := range toUpdate {
			if _, err := tx.Exec(ctx, `UPDATE answers SET is_correct = $1, updated_at = NOW() WHERE id = $2`, u.isCorrect, u.id); err != nil {
				return nil, err
			}
		}
		summary := grading.CalculateGradeSummaryWithBreakdown(ex.QuestionWeights, answers)
		if _, err := tx.Exec(ctx, `
			UPDATE grades SET total_correct = $1, grade = $2, updated_at = NOW()
			WHERE exam_id = $3 AND exam_session_id = $4 AND student_id = $5
		`, summary.TotalCorrect, summary.Grade, ex.ID, sessionID, studentID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return answers, nil
}

func (r *StudentExamRepository) applySubmittedAnswersTx(
	ctx context.Context,
	tx pgx.Tx,
	examID, sessionID, studentID int64,
	submitted []SubmittedDraftAnswer,
) (int, error) {
	if len(submitted) == 0 {
		return 0, nil
	}

	byQID := make(map[int64]any, len(submitted))
	qIDs := make([]int64, 0, len(submitted))
	for _, item := range submitted {
		if item.QuestionID > 0 {
			byQID[item.QuestionID] = item.Answer
			qIDs = append(qIDs, item.QuestionID)
		}
	}
	if len(qIDs) == 0 {
		return 0, nil
	}

	rows, err := tx.Query(ctx, `
		SELECT a.id, a.question_id, COALESCE(a.answer, ''), a.is_correct, q.type, q.answer
		FROM answers a
		JOIN questions q ON q.id = a.question_id
		WHERE a.exam_id = $1 AND a.exam_session_id = $2 AND a.student_id = $3 AND a.question_id = ANY($4)
	`, examID, sessionID, studentID, qIDs)
	if err != nil {
		return 0, err
	}

	type pendingUpdate struct {
		id        int64
		answer    string
		isCorrect string
	}
	var updates []pendingUpdate

	for rows.Next() {
		var ansID, qID int64
		var curAns, curCorrect, qType string
		var qKey []byte
		if err := rows.Scan(&ansID, &qID, &curAns, &curCorrect, &qType, &qKey); err != nil {
			rows.Close()
			return 0, err
		}
		subVal := byQID[qID]
		serialized := grading.SerializeSubmittedAnswer(subVal)
		evaluated := grading.EvaluateAnswer(qType, json.RawMessage(qKey), subVal)

		if curAns != serialized || curCorrect != evaluated {
			updates = append(updates, pendingUpdate{
				id:        ansID,
				answer:    serialized,
				isCorrect: evaluated,
			})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	if len(updates) == 0 {
		return 0, nil
	}

	// Batch UPDATE via PostgreSQL VALUES join
	valueParts := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)*3)
	for i, u := range updates {
		base := i*3 + 1
		valueParts = append(valueParts, fmt.Sprintf("($%d::bigint, $%d::text, $%d::char(1))", base, base+1, base+2))
		args = append(args, u.id, u.answer, u.isCorrect)
	}

	sqlStr := fmt.Sprintf(`
		UPDATE answers AS a
		SET answer = v.answer,
		    is_correct = v.is_correct,
		    updated_at = NOW()
		FROM (VALUES %s) AS v(id, answer, is_correct)
		WHERE a.id = v.id
	`, strings.Join(valueParts, ","))

	if _, err := tx.Exec(ctx, sqlStr, args...); err != nil {
		return 0, err
	}
	return len(updates), nil
}

func (r *StudentExamRepository) loadStudentAnswersWithQuestionsTx(
	ctx context.Context,
	tx pgx.Tx,
	examID, sessionID, studentID int64,
) ([]domain.Answer, error) {
	rows, err := tx.Query(ctx, `
		SELECT a.id, a.exam_id, a.exam_session_id, a.question_id, a.student_id,
		       a.question_order, a.answer_order, COALESCE(a.answer, ''), a.is_correct,
		       a.manual_score, a.is_graded, a.created_at, a.updated_at,
		       q.id, q.type, q.question, q.image, q.answer
		FROM answers a
		JOIN questions q ON q.id = a.question_id
		WHERE a.exam_id = $1 AND a.exam_session_id = $2 AND a.student_id = $3
		ORDER BY a.question_order ASC
	`, examID, sessionID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Answer, 0)
	for rows.Next() {
		var a domain.Answer
		var q domain.Question
		var qKey []byte
		if err := rows.Scan(
			&a.ID, &a.ExamID, &a.ExamSessionID, &a.QuestionID, &a.StudentID,
			&a.QuestionOrder, &a.AnswerOrder, &a.Answer, &a.IsCorrect,
			&a.ManualScore, &a.IsGraded, &a.CreatedAt, &a.UpdatedAt,
			&q.ID, &q.Type, &q.Question, &q.Image, &qKey,
		); err != nil {
			return nil, err
		}
		q.Answer = json.RawMessage(qKey)
		a.Question = &q
		out = append(out, a)
	}
	return out, rows.Err()
}
