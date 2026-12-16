package repository

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"cbt-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExamRepository struct {
	pool *pgxpool.Pool
}

func NewExamRepository(pool *pgxpool.Pool) *ExamRepository {
	return &ExamRepository{pool: pool}
}

func DefaultWeights() domain.QuestionWeights {
	return domain.QuestionWeights{
		"pg":          15,
		"pg_kompleks": 20,
		"benar_salah": 10,
		"menjodohkan": 15,
		"isian":       15,
		"uraian":      25,
	}
}

func GenerateToken6() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, 6)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			out[i] = chars[i%len(chars)]
			continue
		}
		out[i] = chars[n.Int64()]
	}
	return string(out)
}

// --- EXAMS ---

func (r *ExamRepository) ValidateLessonInSchool(ctx context.Context, schoolID, lessonID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lessons WHERE id = $1 AND school_id = $2)`, lessonID, schoolID).Scan(&ok)
	return ok, err
}

func (r *ExamRepository) ValidateClassroomsInSchool(ctx context.Context, schoolID int64, classroomIDs []int64) (bool, error) {
	unique := uniquePositiveIDs(classroomIDs)
	if len(unique) == 0 {
		return false, nil
	}
	var cnt int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM classrooms WHERE school_id = $1 AND id = ANY($2)`, schoolID, unique).Scan(&cnt)
	return cnt == len(unique), err
}

func (r *ExamRepository) ListExams(ctx context.Context, schoolID int64, q string, allowedLessons []int64, page, perPage int) ([]domain.Exam, int64, error) {
	where := []string{"e.school_id = $1"}
	args := []any{schoolID}
	idx := 2

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("e.title ILIKE $%d", idx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		idx++
	}
	if allowedLessons != nil {
		where = append(where, fmt.Sprintf("e.lesson_id = ANY($%d)", idx))
		args = append(args, allowedLessons)
		idx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams e WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT e.id, e.school_id, e.title, e.lesson_id, e.duration, e.description,
		       e.random_question, e.random_answer, e.show_answer, e.question_weights,
		       e.created_at, e.updated_at,
		       l.id, l.title,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = e.id) AS questions_count
		FROM exams e
		JOIN lessons l ON l.id = e.lesson_id
		WHERE %s
		ORDER BY e.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	exams := make([]domain.Exam, 0)
	examIDs := make([]int64, 0)
	for rows.Next() {
		ex, err := scanExamRow(rows)
		if err != nil {
			return nil, 0, err
		}
		exams = append(exams, *ex)
		examIDs = append(examIDs, ex.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if len(examIDs) > 0 {
		classMap, err := r.loadClassroomsForExams(ctx, examIDs)
		if err != nil {
			return nil, 0, err
		}
		for i := range exams {
			if cls, ok := classMap[exams[i].ID]; ok {
				exams[i].Classrooms = cls
			} else {
				exams[i].Classrooms = []domain.Classroom{}
			}
		}
	}
	return exams, total, nil
}

func (r *ExamRepository) ListAllExams(ctx context.Context, schoolID int64, allowedLessons []int64) ([]domain.Exam, error) {
	where := "e.school_id = $1"
	args := []any{schoolID}
	if allowedLessons != nil {
		where += " AND e.lesson_id = ANY($2)"
		args = append(args, allowedLessons)
	}
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT e.id, e.school_id, e.title, e.lesson_id, e.duration, e.description,
		       e.random_question, e.random_answer, e.show_answer, e.question_weights,
		       e.created_at, e.updated_at,
		       l.id, l.title,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = e.id) AS questions_count
		FROM exams e
		JOIN lessons l ON l.id = e.lesson_id
		WHERE %s
		ORDER BY e.id DESC
	`, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exams := make([]domain.Exam, 0)
	examIDs := make([]int64, 0)
	for rows.Next() {
		ex, err := scanExamRow(rows)
		if err != nil {
			return nil, err
		}
		exams = append(exams, *ex)
		examIDs = append(examIDs, ex.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(examIDs) > 0 {
		classMap, err := r.loadClassroomsForExams(ctx, examIDs)
		if err != nil {
			return nil, err
		}
		for i := range exams {
			exams[i].Classrooms = classMap[exams[i].ID]
		}
	}
	return exams, nil
}

func (r *ExamRepository) FindExamByID(ctx context.Context, schoolID, id int64) (*domain.Exam, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT e.id, e.school_id, e.title, e.lesson_id, e.duration, e.description,
		       e.random_question, e.random_answer, e.show_answer, e.question_weights,
		       e.created_at, e.updated_at,
		       l.id, l.title,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = e.id) AS questions_count
		FROM exams e
		JOIN lessons l ON l.id = e.lesson_id
		WHERE e.id = $1 AND e.school_id = $2
		LIMIT 1
	`, id, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		if rows.Err() != nil {
			return nil, rows.Err()
		}
		return nil, ErrNotFound
	}
	ex, err := scanExamRow(rows)
	if err != nil {
		return nil, err
	}
	rows.Close()

	classMap, err := r.loadClassroomsForExams(ctx, []int64{ex.ID})
	if err != nil {
		return nil, err
	}
	ex.Classrooms = classMap[ex.ID]
	if ex.Classrooms == nil {
		ex.Classrooms = []domain.Classroom{}
	}
	return ex, nil
}

func (r *ExamRepository) CreateExam(ctx context.Context, ex *domain.Exam, classroomIDs []int64) (*domain.Exam, error) {
	weights := ex.QuestionWeights
	if len(weights) == 0 {
		weights = DefaultWeights()
	}
	weightsJSON, _ := json.Marshal(weights)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var examID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO exams (school_id, title, lesson_id, duration, description, random_question, random_answer, show_answer, question_weights)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::jsonb)
		RETURNING id
	`, ex.SchoolID, strings.TrimSpace(ex.Title), ex.LessonID, ex.Duration, ex.Description,
		ex.RandomQuestion, ex.RandomAnswer, ex.ShowAnswer, string(weightsJSON)).Scan(&examID)
	if err != nil {
		return nil, err
	}

	for _, cid := range classroomIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO classroom_exam (classroom_id, exam_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, cid, examID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.FindExamByID(ctx, ex.SchoolID, examID)
}

func (r *ExamRepository) UpdateExam(ctx context.Context, ex *domain.Exam, classroomIDs []int64) (*domain.Exam, error) {
	weights := ex.QuestionWeights
	if len(weights) == 0 {
		weights = DefaultWeights()
	}
	weightsJSON, _ := json.Marshal(weights)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE exams SET
			title = $1, lesson_id = $2, duration = $3, description = $4,
			random_question = $5, random_answer = $6, show_answer = $7,
			question_weights = $8::jsonb, updated_at = NOW()
		WHERE id = $9 AND school_id = $10
	`, strings.TrimSpace(ex.Title), ex.LessonID, ex.Duration, ex.Description,
		ex.RandomQuestion, ex.RandomAnswer, ex.ShowAnswer, string(weightsJSON), ex.ID, ex.SchoolID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}

	if _, err := tx.Exec(ctx, `DELETE FROM classroom_exam WHERE exam_id = $1`, ex.ID); err != nil {
		return nil, err
	}
	for _, cid := range classroomIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO classroom_exam (classroom_id, exam_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, cid, ex.ID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.FindExamByID(ctx, ex.SchoolID, ex.ID)
}

func (r *ExamRepository) DeleteExam(ctx context.Context, schoolID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM exams WHERE id = $1 AND school_id = $2`, id, schoolID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ExamRepository) ListAssignedQuestions(ctx context.Context, examID int64, page, perPage int) ([]domain.Question, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exam_questions WHERE exam_id = $1`, examID).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	rows, err := r.pool.Query(ctx, `
		SELECT q.id, q.school_id, q.lesson_id, q.classroom_id, q.type, q.difficulty, q.kompetensi,
		       q.question, q.image,
		       q.option_1, q.option_1_image,
		       q.option_2, q.option_2_image,
		       q.option_3, q.option_3_image,
		       q.option_4, q.option_4_image,
		       q.option_5, q.option_5_image,
		       q.answer, q.created_at, q.updated_at,
		       l.id, l.title,
		       c.id, c.title
		FROM exam_questions eq
		JOIN questions q ON q.id = eq.question_id
		LEFT JOIN lessons l ON l.id = q.lesson_id
		LEFT JOIN classrooms c ON c.id = q.classroom_id
		WHERE eq.exam_id = $1
		ORDER BY q.id DESC
		LIMIT $2 OFFSET $3
	`, examID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Question, 0)
	for rows.Next() {
		q, err := scanQuestionRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *q)
	}
	return items, total, rows.Err()
}

func (r *ExamRepository) ListAvailableQuestions(ctx context.Context, schoolID, examID, lessonID int64) ([]domain.Question, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT q.id, q.school_id, q.lesson_id, q.classroom_id, q.type, q.difficulty, q.kompetensi,
		       q.question, q.image,
		       q.option_1, q.option_1_image,
		       q.option_2, q.option_2_image,
		       q.option_3, q.option_3_image,
		       q.option_4, q.option_4_image,
		       q.option_5, q.option_5_image,
		       q.answer, q.created_at, q.updated_at,
		       l.id, l.title,
		       c.id, c.title
		FROM questions q
		LEFT JOIN lessons l ON l.id = q.lesson_id
		LEFT JOIN classrooms c ON c.id = q.classroom_id
		WHERE q.school_id = $1
		  AND q.lesson_id = $2
		  AND q.id NOT IN (SELECT question_id FROM exam_questions WHERE exam_id = $3)
		ORDER BY q.id DESC
	`, schoolID, lessonID, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Question, 0)
	for rows.Next() {
		q, err := scanQuestionRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *q)
	}
	return items, rows.Err()
}

func (r *ExamRepository) AssignQuestionsRandom(ctx context.Context, schoolID, examID, lessonID int64, count int, classroomFilter string, includeGeneral bool) (int, error) {
	where := []string{
		"school_id = $1",
		"lesson_id = $2",
		"id NOT IN (SELECT question_id FROM exam_questions WHERE exam_id = $3)",
	}
	args := []any{schoolID, lessonID, examID}
	idx := 4

	switch strings.TrimSpace(classroomFilter) {
	case "":
	case "general":
		where = append(where, "classroom_id IS NULL")
	default:
		if includeGeneral {
			where = append(where, fmt.Sprintf("(classroom_id = $%d OR classroom_id IS NULL)", idx))
		} else {
			where = append(where, fmt.Sprintf("classroom_id = $%d", idx))
		}
		args = append(args, classroomFilter)
		idx++
	}

	args = append(args, count)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id FROM questions
		WHERE %s
		ORDER BY RANDOM()
		LIMIT $%d
	`, strings.Join(where, " AND "), idx), args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var qIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		qIDs = append(qIDs, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(qIDs) == 0 {
		return 0, nil
	}

	return r.AssignQuestionsManual(ctx, schoolID, examID, qIDs)
}

func (r *ExamRepository) AssignQuestionsManual(ctx context.Context, schoolID, examID int64, questionIDs []int64) (int, error) {
	if len(questionIDs) == 0 {
		return 0, nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Filter to questions belonging to this school
	rows, err := tx.Query(ctx, `SELECT id FROM questions WHERE school_id = $1 AND id = ANY($2)`, schoolID, questionIDs)
	if err != nil {
		return 0, err
	}
	var validIDs []int64
	for rows.Next() {
		var qid int64
		if err := rows.Scan(&qid); err != nil {
			rows.Close()
			return 0, err
		}
		validIDs = append(validIDs, qid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	inserted := 0
	for _, qid := range validIDs {
		tag, err := tx.Exec(ctx, `
			INSERT INTO exam_questions (exam_id, question_id)
			VALUES ($1, $2)
			ON CONFLICT (exam_id, question_id) DO NOTHING
		`, examID, qid)
		if err != nil {
			return 0, err
		}
		inserted += int(tag.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return inserted, nil
}

func (r *ExamRepository) RemoveQuestionFromExam(ctx context.Context, examID, questionID int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM exam_questions WHERE exam_id = $1 AND question_id = $2`, examID, questionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- EXAM SESSIONS & LAZY TOKEN AUTO-REFRESH ---

func (r *ExamRepository) ListExamSessions(ctx context.Context, schoolID int64, q string, allowedLessons []int64, page, perPage int) ([]domain.ExamSession, int64, error) {
	where := []string{"es.school_id = $1"}
	args := []any{schoolID}
	idx := 2

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("(es.title ILIKE $%d OR e.title ILIKE $%d)", idx, idx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		idx++
	}
	if allowedLessons != nil {
		where = append(where, fmt.Sprintf("e.lesson_id = ANY($%d)", idx))
		args = append(args, allowedLessons)
		idx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_sessions es JOIN exams e ON e.id = es.exam_id WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT es.id, es.school_id, es.exam_id, es.title, COALESCE(es.token, ''), es.token_last_refreshed_at,
		       es.start_time, es.end_time, es.created_at, es.updated_at,
		       e.id, e.title, e.lesson_id, e.duration,
		       l.id, l.title,
		       (SELECT COUNT(*) FROM exam_groups eg WHERE eg.exam_session_id = es.id) AS groups_count
		FROM exam_sessions es
		JOIN exams e ON e.id = es.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		WHERE %s
		ORDER BY es.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	sessions := make([]domain.ExamSession, 0)
	examIDs := make([]int64, 0)
	for rows.Next() {
		var s domain.ExamSession
		var ex domain.Exam
		var l domain.Lesson
		if err := rows.Scan(
			&s.ID, &s.SchoolID, &s.ExamID, &s.Title, &s.Token, &s.TokenLastRefreshedAt,
			&s.StartTime, &s.EndTime, &s.CreatedAt, &s.UpdatedAt,
			&ex.ID, &ex.Title, &ex.LessonID, &ex.Duration,
			&l.ID, &l.Title,
			&s.ExamGroupsCount,
		); err != nil {
			return nil, 0, err
		}
		ex.SchoolID = s.SchoolID
		l.SchoolID = s.SchoolID
		ex.Lesson = &l
		s.Exam = &ex
		sessions = append(sessions, s)
		examIDs = append(examIDs, ex.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	rows.Close()

	if len(examIDs) > 0 {
		classMap, err := r.loadClassroomsForExams(ctx, examIDs)
		if err == nil {
			for i := range sessions {
				sessions[i].Exam.Classrooms = classMap[sessions[i].Exam.ID]
			}
		}
	}

	for i := range sessions {
		_, _ = r.RefreshSessionTokenIfNeeded(ctx, &sessions[i])
	}

	return sessions, total, nil
}

func (r *ExamRepository) FindExamSessionByID(ctx context.Context, schoolID, id int64) (*domain.ExamSession, error) {
	var s domain.ExamSession
	var ex domain.Exam
	var l domain.Lesson
	err := r.pool.QueryRow(ctx, `
		SELECT es.id, es.school_id, es.exam_id, es.title, COALESCE(es.token, ''), es.token_last_refreshed_at,
		       es.start_time, es.end_time, es.created_at, es.updated_at,
		       e.id, e.title, e.lesson_id, e.duration,
		       l.id, l.title,
		       (SELECT COUNT(*) FROM exam_groups eg WHERE eg.exam_session_id = es.id) AS groups_count
		FROM exam_sessions es
		JOIN exams e ON e.id = es.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		WHERE es.id = $1 AND es.school_id = $2
		LIMIT 1
	`, id, schoolID).Scan(
		&s.ID, &s.SchoolID, &s.ExamID, &s.Title, &s.Token, &s.TokenLastRefreshedAt,
		&s.StartTime, &s.EndTime, &s.CreatedAt, &s.UpdatedAt,
		&ex.ID, &ex.Title, &ex.LessonID, &ex.Duration,
		&l.ID, &l.Title,
		&s.ExamGroupsCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	ex.SchoolID = s.SchoolID
	l.SchoolID = s.SchoolID
	ex.Lesson = &l
	s.Exam = &ex
	if classMap, err := r.loadClassroomsForExams(ctx, []int64{ex.ID}); err == nil {
		s.Exam.Classrooms = classMap[ex.ID]
	}
	_, _ = r.RefreshSessionTokenIfNeeded(ctx, &s)
	return &s, nil
}

func (r *ExamRepository) CreateExamSession(ctx context.Context, schoolID, examID int64, title string, startTime, endTime time.Time) (*domain.ExamSession, error) {
	token := GenerateToken6()
	now := time.Now()
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO exam_sessions (school_id, exam_id, title, token, token_last_refreshed_at, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, schoolID, examID, strings.TrimSpace(title), token, now, startTime, endTime).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.FindExamSessionByID(ctx, schoolID, id)
}

func (r *ExamRepository) UpdateExamSession(ctx context.Context, schoolID, id, examID int64, title string, startTime, endTime time.Time) (*domain.ExamSession, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE exam_sessions
		SET exam_id = $1, title = $2, start_time = $3, end_time = $4, updated_at = NOW()
		WHERE id = $5 AND school_id = $6
	`, examID, strings.TrimSpace(title), startTime, endTime, id, schoolID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.FindExamSessionByID(ctx, schoolID, id)
}

func (r *ExamRepository) DeleteExamSession(ctx context.Context, schoolID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM exam_sessions WHERE id = $1 AND school_id = $2`, id, schoolID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ExamRepository) ForceRefreshSessionToken(ctx context.Context, schoolID, id int64) (*domain.ExamSession, error) {
	token := GenerateToken6()
	now := time.Now()
	tag, err := r.pool.Exec(ctx, `
		UPDATE exam_sessions
		SET token = $1, token_last_refreshed_at = $2, updated_at = NOW()
		WHERE id = $3 AND school_id = $4
	`, token, now, id, schoolID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.FindExamSessionByID(ctx, schoolID, id)
}

func (r *ExamRepository) RefreshSessionTokenIfNeeded(ctx context.Context, s *domain.ExamSession) (bool, error) {
	var enabled bool
	var refreshMinutes int
	err := r.pool.QueryRow(ctx, `
		SELECT enable_auto_refresh_token, auto_refresh_token_time
		FROM settings
		WHERE school_id = $1
		LIMIT 1
	`, s.SchoolID).Scan(&enabled, &refreshMinutes)
	if err != nil || !enabled || refreshMinutes <= 0 {
		return false, nil
	}

	lastRefreshed := s.UpdatedAt
	if s.TokenLastRefreshedAt != nil {
		lastRefreshed = *s.TokenLastRefreshedAt
	}

	if time.Since(lastRefreshed) >= time.Duration(refreshMinutes)*time.Minute {
		newToken := GenerateToken6()
		now := time.Now()
		if _, err := r.pool.Exec(ctx, `
			UPDATE exam_sessions
			SET token = $1, token_last_refreshed_at = $2, updated_at = NOW()
			WHERE id = $3
		`, newToken, now, s.ID); err != nil {
			return false, err
		}
		s.Token = newToken
		s.TokenLastRefreshedAt = &now
		return true, nil
	}
	return false, nil
}

// --- ENROLLMENT (exam_groups) ---

func (r *ExamRepository) ListEnrolledStudents(ctx context.Context, sessionID int64, page, perPage int) ([]domain.ExamGroup, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exam_groups WHERE exam_session_id = $1`, sessionID).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	rows, err := r.pool.Query(ctx, `
		SELECT eg.id, eg.exam_id, eg.exam_session_id, eg.student_id, eg.created_at, eg.updated_at,
		       st.id, st.classroom_id, st.nisn, st.name, st.gender,
		       c.id, c.title
		FROM exam_groups eg
		JOIN students st ON st.id = eg.student_id
		JOIN classrooms c ON c.id = st.classroom_id
		WHERE eg.exam_session_id = $1
		ORDER BY c.title ASC, st.name ASC
		LIMIT $2 OFFSET $3
	`, sessionID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	groups := make([]domain.ExamGroup, 0)
	for rows.Next() {
		var g domain.ExamGroup
		var st domain.Student
		var cl domain.Classroom
		if err := rows.Scan(
			&g.ID, &g.ExamID, &g.ExamSessionID, &g.StudentID, &g.CreatedAt, &g.UpdatedAt,
			&st.ID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender,
			&cl.ID, &cl.Title,
		); err != nil {
			return nil, 0, err
		}
		st.Classroom = &cl
		g.Student = &st
		groups = append(groups, g)
	}
	return groups, total, rows.Err()
}

func (r *ExamRepository) ListEnrollableStudents(ctx context.Context, schoolID, examID, sessionID int64) ([]domain.Student, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT st.id, st.school_id, st.classroom_id, st.nisn, st.name, st.gender, st.created_at, st.updated_at,
		       c.id, c.title
		FROM students st
		JOIN classrooms c ON c.id = st.classroom_id
		WHERE st.school_id = $1
		  AND st.classroom_id IN (SELECT classroom_id FROM classroom_exam WHERE exam_id = $2)
		  AND st.id NOT IN (SELECT student_id FROM exam_groups WHERE exam_id = $2 AND exam_session_id = $3)
		ORDER BY c.title ASC, st.name ASC
	`, schoolID, examID, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]domain.Student, 0)
	for rows.Next() {
		var st domain.Student
		var cl domain.Classroom
		if err := rows.Scan(
			&st.ID, &st.SchoolID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &st.CreatedAt, &st.UpdatedAt,
			&cl.ID, &cl.Title,
		); err != nil {
			return nil, err
		}
		cl.SchoolID = st.SchoolID
		st.Classroom = &cl
		students = append(students, st)
	}
	return students, rows.Err()
}

func (r *ExamRepository) EnrollStudents(ctx context.Context, schoolID, examID, sessionID int64, studentIDs []int64) (int, error) {
	if len(studentIDs) == 0 {
		return 0, nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Filter to students belonging to this school
	rows, err := tx.Query(ctx, `SELECT id FROM students WHERE school_id = $1 AND id = ANY($2)`, schoolID, studentIDs)
	if err != nil {
		return 0, err
	}
	var validIDs []int64
	for rows.Next() {
		var sid int64
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return 0, err
		}
		validIDs = append(validIDs, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	count := 0
	for _, sid := range validIDs {
		var exists bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM exam_groups WHERE exam_id = $1 AND exam_session_id = $2 AND student_id = $3)
		`, examID, sessionID, sid).Scan(&exists); err != nil {
			return 0, err
		}
		if exists {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO exam_groups (exam_id, exam_session_id, student_id) VALUES ($1, $2, $3)
		`, examID, sessionID, sid); err != nil {
			return 0, err
		}
		count++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *ExamRepository) UnenrollStudent(ctx context.Context, sessionID, examGroupID int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM exam_groups WHERE id = $1 AND exam_session_id = $2`, examGroupID, sessionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ExamRepository) loadClassroomsForExams(ctx context.Context, examIDs []int64) (map[int64][]domain.Classroom, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT ce.exam_id, c.id, c.title, c.created_at, c.updated_at
		FROM classroom_exam ce
		JOIN classrooms c ON c.id = ce.classroom_id
		WHERE ce.exam_id = ANY($1)
		ORDER BY c.title ASC
	`, examIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64][]domain.Classroom)
	for rows.Next() {
		var eid int64
		var c domain.Classroom
		if err := rows.Scan(&eid, &c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		res[eid] = append(res[eid], c)
	}
	return res, rows.Err()
}

func scanExamRow(rows pgx.Rows) (*domain.Exam, error) {
	var ex domain.Exam
	var l domain.Lesson
	var weightsRaw []byte
	if err := rows.Scan(
		&ex.ID, &ex.SchoolID, &ex.Title, &ex.LessonID, &ex.Duration, &ex.Description,
		&ex.RandomQuestion, &ex.RandomAnswer, &ex.ShowAnswer, &weightsRaw,
		&ex.CreatedAt, &ex.UpdatedAt,
		&l.ID, &l.Title,
		&ex.QuestionsCount,
	); err != nil {
		return nil, err
	}
	l.SchoolID = ex.SchoolID
	ex.Lesson = &l
	if len(weightsRaw) > 0 {
		_ = json.Unmarshal(weightsRaw, &ex.QuestionWeights)
	}
	if len(ex.QuestionWeights) == 0 {
		ex.QuestionWeights = DefaultWeights()
	}
	return &ex, nil
}
