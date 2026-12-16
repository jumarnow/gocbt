package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/grading"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BackofficeRepository struct {
	pool     *pgxpool.Pool
	examRepo *ExamRepository
	cache    cache.Store
}

func NewBackofficeRepository(pool *pgxpool.Pool, examRepo *ExamRepository, cacheStore cache.Store) *BackofficeRepository {
	return &BackofficeRepository{
		pool:     pool,
		examRepo: examRepo,
		cache:    cacheStore,
	}
}

// --- DASHBOARD ---

func (r *BackofficeRepository) GetAdminDashboard(ctx context.Context, schoolID int64) (map[string]any, error) {
	var students, exams, sessions, classrooms, questions, activeSessions int64
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM students WHERE school_id = $1`, schoolID).Scan(&students)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams WHERE school_id = $1`, schoolID).Scan(&exams)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exam_sessions WHERE school_id = $1`, schoolID).Scan(&sessions)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM classrooms WHERE school_id = $1`, schoolID).Scan(&classrooms)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM questions WHERE school_id = $1`, schoolID).Scan(&questions)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exam_sessions WHERE school_id = $1 AND start_time <= NOW() AND end_time >= NOW()`, schoolID).Scan(&activeSessions)

	// Top 10 exams by participation
	type examStat struct {
		Title         string `json:"title"`
		TotalStudents int64  `json:"total_students"`
	}
	examStats := make([]examStat, 0)
	esRows, err := r.pool.Query(ctx, `
		SELECT e.title, COUNT(g.student_id) AS total_students
		FROM grades g
		JOIN exams e ON e.id = g.exam_id
		WHERE e.school_id = $1
		GROUP BY e.id, e.title
		ORDER BY total_students DESC
		LIMIT 10
	`, schoolID)
	if err == nil {
		for esRows.Next() {
			var it examStat
			if err := esRows.Scan(&it.Title, &it.TotalStudents); err == nil {
				examStats = append(examStats, it)
			}
		}
		esRows.Close()
	}

	// Grade distribution
	var d1, d2, d3, d4, d5 int64
	_ = r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN g.grade >= 0 AND g.grade <= 20 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN g.grade > 20 AND g.grade <= 40 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN g.grade > 40 AND g.grade <= 60 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN g.grade > 60 AND g.grade <= 80 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN g.grade > 80 AND g.grade <= 100 THEN 1 ELSE 0 END), 0)
		FROM grades g
		JOIN exams e ON e.id = g.exam_id
		WHERE e.school_id = $1 AND g.end_time IS NOT NULL
	`, schoolID).Scan(&d1, &d2, &d3, &d4, &d5)
	dist := map[string]int64{
		"0-20": d1, "21-40": d2, "41-60": d3, "61-80": d4, "81-100": d5,
	}

	// Live sessions
	liveSessions := r.queryLiveSessions(ctx, schoolID, nil, 5)

	return map[string]any{
		"students":           students,
		"exams":              exams,
		"exam_sessions":      sessions,
		"classrooms":         classrooms,
		"questions":          questions,
		"active_sessions":    activeSessions,
		"exam_stats":         examStats,
		"grade_distribution": dist,
		"live_sessions":      liveSessions,
	}, nil
}

func (r *BackofficeRepository) GetTeacherDashboard(ctx context.Context, schoolID, userID int64, lessonIDs []int64) (map[string]any, error) {
	if lessonIDs == nil {
		lessonIDs = []int64{}
	}
	var examCount, sessionCount, questionCount int64
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams WHERE school_id = $1 AND lesson_id = ANY($2)`, schoolID, lessonIDs).Scan(&examCount)
	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_sessions es JOIN exams e ON e.id = es.exam_id WHERE es.school_id = $1 AND e.lesson_id = ANY($2)
	`, schoolID, lessonIDs).Scan(&sessionCount)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM questions WHERE school_id = $1 AND lesson_id = ANY($2)`, schoolID, lessonIDs).Scan(&questionCount)

	type lessonCountRow struct {
		ID             int64  `json:"id"`
		Title          string `json:"title"`
		QuestionsCount int64  `json:"questions_count"`
	}
	lessons := make([]lessonCountRow, 0)
	lRows, err := r.pool.Query(ctx, `
		SELECT l.id, l.title, COUNT(q.id) AS questions_count
		FROM lessons l
		JOIN lesson_user lu ON lu.lesson_id = l.id AND lu.user_id = $1
		LEFT JOIN questions q ON q.lesson_id = l.id AND q.school_id = $2
		WHERE l.school_id = $2
		GROUP BY l.id, l.title
		ORDER BY l.title ASC
	`, userID, schoolID)
	if err == nil {
		for lRows.Next() {
			var lr lessonCountRow
			if err := lRows.Scan(&lr.ID, &lr.Title, &lr.QuestionsCount); err == nil {
				lessons = append(lessons, lr)
			}
		}
		lRows.Close()
	}

	liveSessions := r.queryLiveSessions(ctx, schoolID, lessonIDs, 5)

	return map[string]any{
		"lesson_count":   len(lessonIDs),
		"question_count": questionCount,
		"exam_count":     examCount,
		"session_count":  sessionCount,
		"lessons":        lessons,
		"live_sessions":  liveSessions,
	}, nil
}

func (r *BackofficeRepository) queryLiveSessions(ctx context.Context, schoolID int64, allowedLessons []int64, limit int) []map[string]any {
	where := "es.school_id = $1 AND es.start_time <= NOW() AND es.end_time >= NOW()"
	args := []any{schoolID}
	idx := 2
	if allowedLessons != nil {
		where += fmt.Sprintf(" AND e.lesson_id = ANY($%d)", idx)
		args = append(args, allowedLessons)
		idx++
	}
	args = append(args, limit)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT es.id, es.title, es.token, es.start_time, es.end_time,
		       e.id, e.title, l.title,
		       (SELECT COUNT(*) FROM exam_groups eg WHERE eg.exam_session_id = es.id) AS participants_count
		FROM exam_sessions es
		JOIN exams e ON e.id = es.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		WHERE %s
		ORDER BY es.start_time DESC
		LIMIT $%d
	`, where, idx), args...)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()

	out := make([]map[string]any, 0)
	for rows.Next() {
		var sid, eid, pCount int64
		var sTitle, token, eTitle, lTitle string
		var startTime, endTime time.Time
		if err := rows.Scan(&sid, &sTitle, &token, &startTime, &endTime, &eid, &eTitle, &lTitle, &pCount); err == nil {
			out = append(out, map[string]any{
				"id":                 sid,
				"title":              sTitle,
				"token":              token,
				"start_time":         startTime,
				"end_time":           endTime,
				"exam_id":            eid,
				"exam_title":         eTitle,
				"lesson_title":       lTitle,
				"participants_count": pCount,
			})
		}
	}
	return out
}

// --- REPORTS & MANUAL GRADING ---

func (r *BackofficeRepository) ListReportExams(ctx context.Context, schoolID int64, lesson, classroom, status string, allowedLessons []int64, page, perPage int) ([]map[string]any, int64, error) {
	where := []string{"e.school_id = $1"}
	args := []any{schoolID}
	idx := 2

	if allowedLessons != nil {
		where = append(where, fmt.Sprintf("e.lesson_id = ANY($%d)", idx))
		args = append(args, allowedLessons)
		idx++
	}
	if strings.TrimSpace(lesson) != "" {
		where = append(where, fmt.Sprintf("l.title = $%d", idx))
		args = append(args, strings.TrimSpace(lesson))
		idx++
	}
	if strings.TrimSpace(classroom) != "" {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM classroom_exam ce JOIN classrooms c ON c.id = ce.classroom_id WHERE ce.exam_id = e.id AND c.title = $%d)", idx))
		args = append(args, strings.TrimSpace(classroom))
		idx++
	}
	if status == "berlangsung" {
		where = append(where, "EXISTS (SELECT 1 FROM exam_sessions es WHERE es.exam_id = e.id AND es.start_time <= NOW() AND es.end_time >= NOW())")
	} else if status == "selesai" {
		where = append(where, "NOT EXISTS (SELECT 1 FROM exam_sessions es WHERE es.exam_id = e.id AND es.start_time <= NOW() AND es.end_time >= NOW())")
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams e JOIN lessons l ON l.id = e.lesson_id WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT e.id, e.title, e.duration, l.id, l.title,
		       (SELECT COUNT(*) FROM grades g WHERE g.exam_id = e.id) AS grades_count,
		       EXISTS (SELECT 1 FROM exam_sessions es WHERE es.exam_id = e.id AND es.start_time <= NOW() AND es.end_time >= NOW()) AS is_live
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

	exams := make([]map[string]any, 0)
	examIDs := make([]int64, 0)
	for rows.Next() {
		var eid, lid, gCount int64
		var eTitle, lTitle string
		var duration int
		var isLive bool
		if err := rows.Scan(&eid, &eTitle, &duration, &lid, &lTitle, &gCount, &isLive); err != nil {
			return nil, 0, err
		}
		st := "selesai"
		if isLive {
			st = "berlangsung"
		}
		exams = append(exams, map[string]any{
			"id":           eid,
			"title":        eTitle,
			"duration":     duration,
			"lesson":       map[string]any{"id": lid, "title": lTitle},
			"grades_count": gCount,
			"status":       st,
		})
		examIDs = append(examIDs, eid)
	}
	rows.Close()

	if len(examIDs) > 0 {
		classMap, err := r.examRepo.loadClassroomsForExams(ctx, examIDs)
		if err == nil {
			for i := range exams {
				eid := exams[i]["id"].(int64)
				exams[i]["classrooms"] = classMap[eid]
			}
		}
	}
	return exams, total, nil
}

func (r *BackofficeRepository) GetReportExamDetail(ctx context.Context, schoolID, examID int64, classroomID *int64, page, perPage int) (map[string]any, error) {
	exam, err := r.examRepo.FindExamByID(ctx, schoolID, examID)
	if err != nil {
		return nil, err
	}

	// Pick grade matching session where student actually has answers (or all grades if none)
	where := []string{"g.exam_id = $1"}
	args := []any{examID}
	idx := 2

	if classroomID != nil && *classroomID > 0 {
		where = append(where, fmt.Sprintf("st.classroom_id = $%d", idx))
		args = append(args, *classroomID)
		idx++
	}

	whereClause := strings.Join(where, " AND ")

	// Stats across filtered grades
	var total int64
	var avgVal, maxVal, minVal *float64
	_ = r.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT COUNT(*), AVG(g.grade), MAX(g.grade), MIN(g.grade)
		FROM grades g
		JOIN students st ON st.id = g.student_id
		WHERE %s
	`, whereClause), args...).Scan(&total, &avgVal, &maxVal, &minVal)

	formatStat := func(p *float64) string {
		if p == nil || total == 0 {
			return "-"
		}
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.1f", *p), "0"), ".")
	}

	offset := (page - 1) * perPage
	listArgs := append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT g.id, g.exam_id, g.exam_session_id, g.student_id, g.duration, g.start_time, g.end_time,
		       g.total_correct, g.grade, g.leave_count, g.is_blocked,
		       st.nisn, st.name, c.id, c.title,
		       es.title,
		       COALESCE((
		         SELECT COUNT(*) FROM answers a
		         JOIN questions q ON q.id = a.question_id
		         WHERE a.exam_id = g.exam_id AND a.exam_session_id = g.exam_session_id
		           AND a.student_id = g.student_id AND q.type IN ('isian', 'uraian') AND a.is_graded = 'N'
		       ), 0) AS pending_manual
		FROM grades g
		JOIN students st ON st.id = g.student_id
		JOIN classrooms c ON c.id = st.classroom_id
		JOIN exam_sessions es ON es.id = g.exam_session_id
		WHERE %s
		ORDER BY g.grade DESC, st.name ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), listArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	gradesList := make([]map[string]any, 0)
	for rows.Next() {
		var gid, eid, esid, sid, durMs, cid int64
		var totalCorrect, leaveCount, pendingManual int
		var gradeScore float64
		var startTime, endTime *time.Time
		var isBlocked bool
		var nisn, stName, cTitle, sTitle string
		if err := rows.Scan(
			&gid, &eid, &esid, &sid, &durMs, &startTime, &endTime,
			&totalCorrect, &gradeScore, &leaveCount, &isBlocked,
			&nisn, &stName, &cid, &cTitle, &sTitle, &pendingManual,
		); err != nil {
			return nil, err
		}
		gradesList = append(gradesList, map[string]any{
			"id":              gid,
			"exam_id":         eid,
			"exam_session_id": esid,
			"student_id":      sid,
			"duration":        durMs,
			"start_time":      startTime,
			"end_time":        endTime,
			"total_correct":   totalCorrect,
			"grade":           gradeScore,
			"leave_count":     leaveCount,
			"is_blocked":      isBlocked,
			"pending_manual":  pendingManual,
			"student": map[string]any{
				"id":        sid,
				"nisn":      nisn,
				"name":      stName,
				"classroom": map[string]any{"id": cid, "title": cTitle},
			},
			"exam_session": map[string]any{
				"id":    esid,
				"title": sTitle,
			},
		})
	}

	return map[string]any{
		"exam":   exam,
		"grades": gradesList,
		"meta": map[string]any{
			"current_page": page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    int(math.Max(1, math.Ceil(float64(total)/float64(perPage)))),
		},
		"stats": map[string]any{
			"total":   total,
			"avg":     formatStat(avgVal),
			"highest": formatStat(maxVal),
			"lowest":  formatStat(minVal),
		},
	}, nil
}

func (r *BackofficeRepository) AnalyzeStudentExam(ctx context.Context, schoolID, examID, studentID int64, seRepo *StudentExamRepository) (map[string]any, error) {
	exam, err := r.examRepo.FindExamByID(ctx, schoolID, examID)
	if err != nil {
		return nil, err
	}

	var st domain.Student
	var cl domain.Classroom
	err = r.pool.QueryRow(ctx, `
		SELECT st.id, st.school_id, st.classroom_id, st.nisn, st.name, st.gender, c.id, c.title
		FROM students st
		JOIN classrooms c ON c.id = st.classroom_id
		WHERE st.id = $1 AND st.school_id = $2 LIMIT 1
	`, studentID, schoolID).Scan(&st.ID, &st.SchoolID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &cl.ID, &cl.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	st.Classroom = &cl

	var sessionID int64
	err = r.pool.QueryRow(ctx, `
		SELECT exam_session_id FROM answers WHERE exam_id = $1 AND student_id = $2 LIMIT 1
	`, examID, studentID).Scan(&sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(ctx, `
			SELECT exam_session_id FROM grades WHERE exam_id = $1 AND student_id = $2 LIMIT 1
		`, examID, studentID).Scan(&sessionID)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var answers []domain.Answer
	if sessionID > 0 {
		answers, err = seRepo.SyncAndLoadStudentAnswers(ctx, exam, studentID, sessionID)
		if err != nil {
			return nil, err
		}
	} else {
		answers = []domain.Answer{}
	}

	var grade *domain.Grade
	if sessionID > 0 {
		g, gErr := seRepo.FindOrCreateGrade(ctx, examID, sessionID, studentID, exam.Duration)
		if gErr == nil {
			grade = g
		}
	}

	pendingGrading := 0
	for _, a := range answers {
		if a.Question != nil && (a.Question.Type == "isian" || a.Question.Type == "uraian") && a.IsGraded != "Y" {
			pendingGrading++
		}
	}

	summary := grading.CalculateGradeSummaryWithBreakdown(exam.QuestionWeights, answers)

	return map[string]any{
		"exam":             exam,
		"student":          st,
		"answers":          answers,
		"grade":            grade,
		"question_weights": exam.QuestionWeights,
		"pending_grading":  pendingGrading,
		"breakdown":        summary.Breakdown,
	}, nil
}

func (r *BackofficeRepository) GradeManualAnswer(ctx context.Context, schoolID, examID, answerID int64, score float64, seRepo *StudentExamRepository) (float64, error) {
	if _, err := r.examRepo.FindExamByID(ctx, schoolID, examID); err != nil {
		return 0, err
	}
	isCorrect := "N"
	if score >= 50 {
		isCorrect = "Y"
	}

	var studentID, sessionID int64
	err := r.pool.QueryRow(ctx, `
		UPDATE answers
		SET manual_score = $1, is_graded = 'Y', is_correct = $2, updated_at = NOW()
		WHERE id = $3 AND exam_id = $4
		RETURNING student_id, exam_session_id
	`, score, isCorrect, answerID, examID).Scan(&studentID, &sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}

	return r.RecalculateStudentGrade(ctx, schoolID, examID, studentID, &sessionID, seRepo)
}

func (r *BackofficeRepository) RecalculateStudentGrade(ctx context.Context, schoolID, examID, studentID int64, sessionIDOpt *int64, seRepo *StudentExamRepository) (float64, error) {
	exam, err := r.examRepo.FindExamByID(ctx, schoolID, examID)
	if err != nil {
		return 0, err
	}

	var sid int64
	if sessionIDOpt != nil && *sessionIDOpt > 0 {
		sid = *sessionIDOpt
	} else {
		_ = r.pool.QueryRow(ctx, `
			SELECT exam_session_id FROM answers WHERE exam_id = $1 AND student_id = $2 LIMIT 1
		`, examID, studentID).Scan(&sid)
		if sid == 0 {
			_ = r.pool.QueryRow(ctx, `
				SELECT exam_session_id FROM grades WHERE exam_id = $1 AND student_id = $2 LIMIT 1
			`, examID, studentID).Scan(&sid)
		}
	}
	if sid == 0 {
		return 0, ErrNotFound
	}

	answers, err := seRepo.SyncAndLoadStudentAnswers(ctx, exam, studentID, sid)
	if err != nil {
		return 0, err
	}
	summary := grading.CalculateGradeSummaryWithBreakdown(exam.QuestionWeights, answers)
	_, err = r.pool.Exec(ctx, `
		UPDATE grades SET total_correct = $1, grade = $2, updated_at = NOW()
		WHERE exam_id = $3 AND exam_session_id = $4 AND student_id = $5
	`, summary.TotalCorrect, summary.Grade, examID, sid, studentID)
	if err != nil {
		return 0, err
	}
	return summary.Grade, nil
}

func (r *BackofficeRepository) UnblockGrade(ctx context.Context, schoolID, gradeID int64, allowedLessons []int64) error {
	var lessonID int64
	err := r.pool.QueryRow(ctx, `
		SELECT e.lesson_id FROM grades g JOIN exams e ON e.id = g.exam_id WHERE g.id = $1 AND e.school_id = $2
	`, gradeID, schoolID).Scan(&lessonID)
	if err != nil {
		return ErrNotFound
	}
	if allowedLessons != nil && !containsInt64(allowedLessons, lessonID) {
		return errors.New("forbidden")
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE grades SET is_blocked = FALSE, leave_count = 0, updated_at = NOW() WHERE id = $1
	`, gradeID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *BackofficeRepository) FinalizeGrade(ctx context.Context, schoolID, gradeID int64, allowedLessons []int64, seRepo *StudentExamRepository) (float64, error) {
	var examID, sessionID, studentID, lessonID int64
	err := r.pool.QueryRow(ctx, `
		SELECT g.exam_id, g.exam_session_id, g.student_id, e.lesson_id
		FROM grades g JOIN exams e ON e.id = g.exam_id
		WHERE g.id = $1 AND e.school_id = $2 LIMIT 1
	`, gradeID, schoolID).Scan(&examID, &sessionID, &studentID, &lessonID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if allowedLessons != nil && !containsInt64(allowedLessons, lessonID) {
		return 0, errors.New("forbidden")
	}

	exam, err := r.examRepo.FindExamByID(ctx, schoolID, examID)
	if err != nil {
		return 0, err
	}
	answers, err := seRepo.SyncAndLoadStudentAnswers(ctx, exam, studentID, sessionID)
	if err != nil {
		return 0, err
	}
	summary := grading.CalculateGradeSummaryWithBreakdown(exam.QuestionWeights, answers)

	_, err = r.pool.Exec(ctx, `
		UPDATE grades
		SET start_time = COALESCE(start_time, NOW()),
		    end_time = COALESCE(end_time, NOW()),
		    is_blocked = FALSE,
		    total_correct = $1,
		    grade = $2,
		    updated_at = NOW()
		WHERE id = $3
	`, summary.TotalCorrect, summary.Grade, gradeID)
	if err != nil {
		return 0, err
	}
	return summary.Grade, nil
}

func (r *BackofficeRepository) GetGradesForExport(ctx context.Context, schoolID, examID int64, classroomID *int64) (*domain.Exam, []map[string]any, error) {
	exam, err := r.examRepo.FindExamByID(ctx, schoolID, examID)
	if err != nil {
		return nil, nil, err
	}

	where := "g.exam_id = $1"
	args := []any{examID}
	if classroomID != nil && *classroomID > 0 {
		where += " AND st.classroom_id = $2"
		args = append(args, *classroomID)
	}

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT st.name, es.title, c.title, l.title, g.total_correct, g.grade
		FROM grades g
		JOIN students st ON st.id = g.student_id
		JOIN classrooms c ON c.id = st.classroom_id
		JOIN exam_sessions es ON es.id = g.exam_session_id
		JOIN exams e ON e.id = g.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		WHERE %s
		ORDER BY c.title ASC, st.name ASC
	`, where), args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	out := make([]map[string]any, 0)
	for rows.Next() {
		var stName, esTitle, cTitle, lTitle string
		var totalCorrect int
		var grade float64
		if err := rows.Scan(&stName, &esTitle, &cTitle, &lTitle, &totalCorrect, &grade); err != nil {
			return nil, nil, err
		}
		out = append(out, map[string]any{
			"student_name":  stName,
			"session_title": esTitle,
			"classroom":     cTitle,
			"lesson_title":  lTitle,
			"total_correct": totalCorrect,
			"grade":         grade,
		})
	}
	return exam, out, rows.Err()
}

// --- LIVE MONITORING ---

func (r *BackofficeRepository) GetSessionMonitoring(ctx context.Context, schoolID, sessionID int64, search, statusFilter string, page, perPage int) (map[string]any, error) {
	session, err := r.examRepo.FindExamSessionByID(ctx, schoolID, sessionID)
	if err != nil {
		return nil, err
	}

	var totalQuestions int64
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exam_questions WHERE exam_id = $1`, session.ExamID).Scan(&totalQuestions)

	rows, err := r.pool.Query(ctx, `
		SELECT eg.student_id, st.nisn, st.name, c.title,
		       (st.session_id IS NOT NULL AND st.session_id <> '') AS has_login_session,
		       g.id, g.duration, g.start_time, g.end_time, g.leave_count, g.is_blocked, g.grade,
		       COALESCE((
		         SELECT COUNT(*) FROM answers a
		         WHERE a.exam_id = eg.exam_id AND a.exam_session_id = eg.exam_session_id
		           AND a.student_id = eg.student_id AND a.answer IS NOT NULL AND a.answer <> '' AND a.answer <> '0'
		       ), 0) AS answered_count
		FROM exam_groups eg
		JOIN students st ON st.id = eg.student_id
		JOIN classrooms c ON c.id = st.classroom_id
		LEFT JOIN grades g ON g.exam_id = eg.exam_id AND g.exam_session_id = eg.exam_session_id AND g.student_id = eg.student_id
		WHERE eg.exam_session_id = $1
		ORDER BY c.title ASC, st.name ASC
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := map[string]int{
		"total":      0,
		"online":     0,
		"offline":    0,
		"violations": 0,
		"finished":   0,
	}

	all := make([]map[string]any, 0)
	searchLower := strings.ToLower(strings.TrimSpace(search))

	for rows.Next() {
		var studentID, answeredCount int64
		var nisn, stName, classTitle string
		var hasLogin bool
		var gradeID, durMs *int64
		var startTime, endTime *time.Time
		var leaveCount *int
		var isBlocked *bool
		var gradeVal *float64

		if err := rows.Scan(
			&studentID, &nisn, &stName, &classTitle, &hasLogin,
			&gradeID, &durMs, &startTime, &endTime, &leaveCount, &isBlocked, &gradeVal,
			&answeredCount,
		); err != nil {
			return nil, err
		}

		lv := 0
		if leaveCount != nil {
			lv = *leaveCount
		}
		blocked := isBlocked != nil && *isBlocked
		remMs := int64(session.Exam.Duration) * 60000
		if durMs != nil {
			remMs = *durMs
		}

		_, isPresent := r.cache.Get(PresenceCacheKey(sessionID, studentID))

		stStatus := "belum_mulai"
		if blocked {
			stStatus = "diblokir"
		} else if endTime != nil {
			stStatus = "selesai"
			stats["finished"]++
		} else if startTime != nil {
			if isPresent {
				stStatus = "online"
				stats["online"]++
			} else {
				stStatus = "offline"
				stats["offline"]++
			}
		}

		stats["total"]++
		if lv > 0 || blocked {
			stats["violations"] += lv
			if lv == 0 && blocked {
				stats["violations"]++
			}
		}

		if searchLower != "" && !strings.Contains(strings.ToLower(stName), searchLower) && !strings.Contains(strings.ToLower(nisn), searchLower) {
			continue
		}
		if statusFilter != "" && stStatus != statusFilter {
			continue
		}

		all = append(all, map[string]any{
			"student_id":        studentID,
			"grade_id":          gradeID,
			"nisn":              nisn,
			"name":              stName,
			"classroom":         classTitle,
			"status":            stStatus,
			"remaining_ms":      remMs,
			"answered_count":    answeredCount,
			"total_questions":   totalQuestions,
			"leave_count":       lv,
			"is_blocked":        blocked,
			"has_login_session": hasLogin,
			"grade":             gradeVal,
		})
	}

	totalFiltered := len(all)
	startIdx := (page - 1) * perPage
	if startIdx > totalFiltered {
		startIdx = totalFiltered
	}
	endIdx := startIdx + perPage
	if endIdx > totalFiltered {
		endIdx = totalFiltered
	}

	return map[string]any{
		"session":      session,
		"stats":        stats,
		"participants": all[startIdx:endIdx],
		"meta": map[string]any{
			"current_page": page,
			"per_page":     perPage,
			"total":        totalFiltered,
			"last_page":    int(math.Max(1, math.Ceil(float64(totalFiltered)/float64(perPage)))),
		},
	}, nil
}

func (r *BackofficeRepository) ResetStudentLoginSession(ctx context.Context, schoolID, studentID int64) error {
	r.cache.Delete(studentSessionCacheKey(studentID))
	tag, err := r.pool.Exec(ctx, `UPDATE students SET session_id = NULL, updated_at = NOW() WHERE id = $1 AND school_id = $2`, studentID, schoolID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- SETTINGS, PRINT CARDS, & RESET DATA ---

func (r *BackofficeRepository) GetFullSettings(ctx context.Context, schoolID int64) (*domain.Setting, error) {
	var s domain.Setting
	var cardRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, school_id, app_name, app_logo, enable_min_time_submit, min_time_submit,
		       enable_auto_block, enable_fullscreen, enable_auto_refresh_token, auto_refresh_token_time,
		       exam_card_settings, created_at, updated_at
		FROM settings
		WHERE school_id = $1
		LIMIT 1
	`, schoolID).Scan(
		&s.ID, &s.SchoolID, &s.AppName, &s.AppLogo, &s.EnableMinTimeSubmit, &s.MinTimeSubmit,
		&s.EnableAutoBlock, &s.EnableFullscreen, &s.EnableAutoRefreshToken, &s.AutoRefreshTokenTime,
		&cardRaw, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		var schoolName string
		if err2 := r.pool.QueryRow(ctx, `SELECT name FROM schools WHERE id = $1 LIMIT 1`, schoolID).Scan(&schoolName); err2 != nil || strings.TrimSpace(schoolName) == "" {
			schoolName = "YUME CBT"
		}
		err = r.pool.QueryRow(ctx, `
			INSERT INTO settings (school_id, app_name, enable_min_time_submit, min_time_submit, enable_auto_block, enable_fullscreen, enable_auto_refresh_token, auto_refresh_token_time)
			VALUES ($1, $2, FALSE, 0, FALSE, FALSE, FALSE, 15)
			RETURNING id, school_id, app_name, app_logo, enable_min_time_submit, min_time_submit,
			          enable_auto_block, enable_fullscreen, enable_auto_refresh_token, auto_refresh_token_time,
			          exam_card_settings, created_at, updated_at
		`, schoolID, schoolName).Scan(
			&s.ID, &s.SchoolID, &s.AppName, &s.AppLogo, &s.EnableMinTimeSubmit, &s.MinTimeSubmit,
			&s.EnableAutoBlock, &s.EnableFullscreen, &s.EnableAutoRefreshToken, &s.AutoRefreshTokenTime,
			&cardRaw, &s.CreatedAt, &s.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if len(cardRaw) > 0 {
		s.ExamCardSettings = json.RawMessage(cardRaw)
	}
	return &s, nil
}

func (r *BackofficeRepository) UpdateSettings(ctx context.Context, schoolID int64, s *domain.Setting) (*domain.Setting, error) {
	_, err := r.pool.Exec(ctx, `
		UPDATE settings
		SET app_name = $1, app_logo = $2, enable_min_time_submit = $3, min_time_submit = $4,
		    enable_auto_block = $5, enable_fullscreen = $6, enable_auto_refresh_token = $7, auto_refresh_token_time = $8,
		    updated_at = NOW()
		WHERE id = $9 AND school_id = $10
	`, s.AppName, s.AppLogo, s.EnableMinTimeSubmit, s.MinTimeSubmit,
		s.EnableAutoBlock, s.EnableFullscreen, s.EnableAutoRefreshToken, s.AutoRefreshTokenTime, s.ID, schoolID)
	if err != nil {
		return nil, err
	}
	r.cache.Delete(fmt.Sprintf("app_setting:%d", schoolID))
	return r.GetFullSettings(ctx, schoolID)
}

func (r *BackofficeRepository) UpdateExamCardSettings(ctx context.Context, schoolID, settingID int64, cardJSON json.RawMessage) error {
	var arg any
	if len(cardJSON) == 0 || string(cardJSON) == "null" {
		arg = nil
	} else {
		arg = string(cardJSON)
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE settings SET exam_card_settings = $1::jsonb, updated_at = NOW() WHERE id = $2 AND school_id = $3
	`, arg, settingID, schoolID)
	if err == nil {
		r.cache.Delete(fmt.Sprintf("app_setting:%d", schoolID))
	}
	return err
}

func (r *BackofficeRepository) GetStudentsByClassroomID(ctx context.Context, schoolID, classroomID int64) ([]domain.Student, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, school_id, classroom_id, nisn, name, gender, created_at, updated_at
		FROM students
		WHERE classroom_id = $1 AND school_id = $2
		ORDER BY name ASC
	`, classroomID, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Student, 0)
	for rows.Next() {
		var s domain.Student
		if err := rows.Scan(&s.ID, &s.SchoolID, &s.ClassroomID, &s.NISN, &s.Name, &s.Gender, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type PrintCardStudentRow struct {
	ID        int64  `json:"id"`
	NISN      string `json:"nisn"`
	Name      string `json:"name"`
	Password  string `json:"password"`
	Gender    string `json:"gender"`
	Classroom string `json:"classroom"`
}

func (r *BackofficeRepository) GetStudentsForPrintCards(ctx context.Context, schoolID int64, studentIDs []int64) ([]PrintCardStudentRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT st.id, st.nisn, st.name, st.password, st.gender, c.title
		FROM students st
		JOIN classrooms c ON c.id = st.classroom_id
		WHERE st.id = ANY($1) AND st.school_id = $2
		ORDER BY c.title ASC, st.name ASC
	`, studentIDs, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PrintCardStudentRow, 0)
	for rows.Next() {
		var row PrintCardStudentRow
		if err := rows.Scan(&row.ID, &row.NISN, &row.Name, &row.Password, &row.Gender, &row.Classroom); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *BackofficeRepository) ResetAcademicData(ctx context.Context, schoolID int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	queries := []string{
		`DELETE FROM grades g USING exams e WHERE g.exam_id = e.id AND e.school_id = $1`,
		`DELETE FROM answers a USING exams e WHERE a.exam_id = e.id AND e.school_id = $1`,
		`DELETE FROM exam_groups eg USING exams e WHERE eg.exam_id = e.id AND e.school_id = $1`,
		`DELETE FROM exam_sessions WHERE school_id = $1`,
		`DELETE FROM exam_questions eq USING exams e WHERE eq.exam_id = e.id AND e.school_id = $1`,
		`DELETE FROM classroom_exam ce USING exams e WHERE ce.exam_id = e.id AND e.school_id = $1`,
		`DELETE FROM exams WHERE school_id = $1`,
		`DELETE FROM questions WHERE school_id = $1`,
		`DELETE FROM students WHERE school_id = $1`,
		`DELETE FROM classrooms WHERE school_id = $1`,
		`DELETE FROM lesson_user lu USING lessons l WHERE lu.lesson_id = l.id AND l.school_id = $1`,
		`DELETE FROM lessons WHERE school_id = $1`,
		`DELETE FROM users WHERE school_id = $1 AND role = 'guru'`,
	}
	for _, q := range queries {
		if _, err := tx.Exec(ctx, q, schoolID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	r.cache.Delete(fmt.Sprintf("app_setting:%d", schoolID))
	r.cache.Delete(fmt.Sprintf("students_total_count:%d", schoolID))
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

func studentSessionCacheKey(studentID int64) string {
	return fmt.Sprintf("student_sid:%d", studentID)
}
