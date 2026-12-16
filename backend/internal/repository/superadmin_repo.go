package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SchoolInput struct {
	Name        string
	Code        *string
	Address     *string
	Phone       *string
	Email       *string
	IsActive    bool
	MaxStudents *int
	ExpiredAt   *time.Time
}

type LiveExamSummary struct {
	ActiveSchoolsCount    int64 `json:"active_schools_count"`
	ActiveSessionsCount   int64 `json:"active_sessions_count"`
	EnrolledStudentsCount int64 `json:"enrolled_students_count"`
	InProgressCount       int64 `json:"in_progress_students_count"`
	OnlineStudentsCount   int64 `json:"online_students_count"`
	FinishedStudentsCount int64 `json:"finished_students_count"`
}

type LiveSessionActivity struct {
	ID              int64     `json:"id"`
	SchoolID        int64     `json:"school_id"`
	Title           string    `json:"title"`
	ExamID          int64     `json:"exam_id"`
	ExamTitle       string    `json:"exam_title"`
	LessonTitle     string    `json:"lesson_title"`
	StartTime       time.Time `json:"start_time"`
	EndTime         time.Time `json:"end_time"`
	EnrolledCount   int64     `json:"enrolled_count"`
	InProgressCount int64     `json:"in_progress_count"`
	OnlineCount     int64     `json:"online_count"`
	FinishedCount   int64     `json:"finished_count"`
}

type LiveSchoolActivity struct {
	SchoolID              int64                 `json:"school_id"`
	SchoolName            string                `json:"school_name"`
	SchoolCode            *string               `json:"school_code"`
	ActiveSessionsCount   int64                 `json:"active_sessions_count"`
	EnrolledStudentsCount int64                 `json:"enrolled_students_count"`
	InProgressCount       int64                 `json:"in_progress_students_count"`
	OnlineStudentsCount   int64                 `json:"online_students_count"`
	FinishedStudentsCount int64                 `json:"finished_students_count"`
	Sessions              []LiveSessionActivity `json:"sessions"`
}

type LiveExamOverview struct {
	Summary     LiveExamSummary      `json:"summary"`
	Schools     []LiveSchoolActivity `json:"schools"`
	CollectedAt time.Time            `json:"collected_at"`
}

type SuperAdminRepository struct {
	pool  *pgxpool.Pool
	cache cache.Store
}

func NewSuperAdminRepository(pool *pgxpool.Pool, cacheStore cache.Store) *SuperAdminRepository {
	return &SuperAdminRepository{pool: pool, cache: cacheStore}
}

func (r *SuperAdminRepository) GetDashboard(ctx context.Context) (map[string]any, error) {
	var totalSchools, activeSchools, inactiveSchools, expiredSchools int64
	var totalAdmins, totalTeachers, totalStudents int64

	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schools`).Scan(&totalSchools)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schools WHERE is_active = TRUE AND (expired_at IS NULL OR expired_at >= NOW())`).Scan(&activeSchools)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schools WHERE is_active = FALSE`).Scan(&inactiveSchools)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schools WHERE is_active = TRUE AND expired_at IS NOT NULL AND expired_at < NOW()`).Scan(&expiredSchools)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&totalAdmins)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role = 'guru'`).Scan(&totalTeachers)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM students`).Scan(&totalStudents)

	schools, _, err := r.ListSchools(ctx, "", "", 1, 20)
	if err != nil {
		return nil, err
	}

	liveOverview, err := r.GetLiveExams(ctx, "")
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"total_schools":       totalSchools,
		"active_schools":      activeSchools,
		"inactive_schools":    inactiveSchools,
		"expired_schools":     expiredSchools,
		"total_school_admins": totalAdmins,
		"total_teachers":      totalTeachers,
		"total_students":      totalStudents,
		"schools":             schools,
		"live_summary":        liveOverview.Summary,
		"live_schools":        liveOverview.Schools,
	}, nil
}

func (r *SuperAdminRepository) GetLiveExams(ctx context.Context, q string) (*LiveExamOverview, error) {
	where := []string{
		"es.start_time <= NOW()",
		"es.end_time >= NOW()",
		"sc.is_active = TRUE",
	}
	args := []any{}
	idx := 1

	if trimmed := strings.TrimSpace(q); trimmed != "" {
		where = append(where, fmt.Sprintf("(sc.name ILIKE $%d OR COALESCE(sc.code, '') ILIKE $%d OR es.title ILIKE $%d OR e.title ILIKE $%d)", idx, idx, idx, idx))
		args = append(args, "%"+trimmed+"%")
		idx++
	}

	whereClause := strings.Join(where, " AND ")
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT es.id, es.school_id, es.title, es.start_time, es.end_time,
		       e.id, e.title, l.title,
		       sc.name, sc.code,
		       (SELECT COUNT(*) FROM exam_groups eg WHERE eg.exam_session_id = es.id) AS enrolled_count,
		       (SELECT COUNT(*) FROM grades g WHERE g.exam_session_id = es.id AND g.start_time IS NOT NULL AND g.end_time IS NULL AND g.is_blocked = FALSE) AS in_progress_count,
		       (SELECT COUNT(*) FROM grades g WHERE g.exam_session_id = es.id AND g.end_time IS NOT NULL) AS finished_count
		FROM exam_sessions es
		JOIN exams e ON e.id = es.exam_id
		JOIN lessons l ON l.id = e.lesson_id
		JOIN schools sc ON sc.id = es.school_id
		WHERE %s
		ORDER BY sc.name ASC, es.start_time DESC
	`, whereClause), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Collect online presence counts in bulk for all active sessions
	onlineBySession := make(map[int64]int64)
	if r.cache != nil {
		pRows, pErr := r.pool.Query(ctx, `
			SELECT g.exam_session_id, g.student_id
			FROM grades g
			JOIN exam_sessions es ON es.id = g.exam_session_id
			WHERE es.start_time <= NOW() AND es.end_time >= NOW()
			  AND g.start_time IS NOT NULL AND g.end_time IS NULL AND g.is_blocked = FALSE
		`)
		if pErr == nil {
			for pRows.Next() {
				var sessID, stID int64
				if err := pRows.Scan(&sessID, &stID); err == nil {
					if _, present := r.cache.Get(PresenceCacheKey(sessID, stID)); present {
						onlineBySession[sessID]++
					}
				}
			}
			pRows.Close()
		}
	}

	schoolIndex := make(map[int64]int)
	schools := make([]LiveSchoolActivity, 0)
	var summary LiveExamSummary

	for rows.Next() {
		var sess LiveSessionActivity
		var schoolName string
		var schoolCode *string
		if err := rows.Scan(
			&sess.ID, &sess.SchoolID, &sess.Title, &sess.StartTime, &sess.EndTime,
			&sess.ExamID, &sess.ExamTitle, &sess.LessonTitle,
			&schoolName, &schoolCode,
			&sess.EnrolledCount, &sess.InProgressCount, &sess.FinishedCount,
		); err != nil {
			return nil, err
		}

		sess.OnlineCount = onlineBySession[sess.ID]
		if sess.OnlineCount > sess.InProgressCount {
			sess.OnlineCount = sess.InProgressCount
		}

		pos, exists := schoolIndex[sess.SchoolID]
		if !exists {
			pos = len(schools)
			schoolIndex[sess.SchoolID] = pos
			schools = append(schools, LiveSchoolActivity{
				SchoolID:   sess.SchoolID,
				SchoolName: schoolName,
				SchoolCode: schoolCode,
				Sessions:   []LiveSessionActivity{},
			})
		}

		schools[pos].ActiveSessionsCount++
		schools[pos].EnrolledStudentsCount += sess.EnrolledCount
		schools[pos].InProgressCount += sess.InProgressCount
		schools[pos].OnlineStudentsCount += sess.OnlineCount
		schools[pos].FinishedStudentsCount += sess.FinishedCount
		schools[pos].Sessions = append(schools[pos].Sessions, sess)

		summary.ActiveSessionsCount++
		summary.EnrolledStudentsCount += sess.EnrolledCount
		summary.InProgressCount += sess.InProgressCount
		summary.OnlineStudentsCount += sess.OnlineCount
		summary.FinishedStudentsCount += sess.FinishedCount
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	summary.ActiveSchoolsCount = int64(len(schools))

	return &LiveExamOverview{
		Summary:     summary,
		Schools:     schools,
		CollectedAt: time.Now(),
	}, nil
}

func (r *SuperAdminRepository) ListSchools(ctx context.Context, q, statusFilter string, page, perPage int) ([]domain.School, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	idx := 1

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("(sc.name ILIKE $%d OR COALESCE(sc.code, '') ILIKE $%d OR COALESCE(sc.email, '') ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		idx++
	}
	switch strings.TrimSpace(statusFilter) {
	case "active":
		where = append(where, "sc.is_active = TRUE AND (sc.expired_at IS NULL OR sc.expired_at >= NOW())")
	case "inactive":
		where = append(where, "sc.is_active = FALSE")
	case "expired":
		where = append(where, "sc.is_active = TRUE AND sc.expired_at IS NOT NULL AND sc.expired_at < NOW()")
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM schools sc WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT sc.id, sc.name, sc.code, sc.address, sc.phone, sc.email,
		       sc.is_active, sc.max_students, sc.expired_at, sc.created_at, sc.updated_at,
		       (SELECT COUNT(*) FROM students st WHERE st.school_id = sc.id) AS students_count,
		       (SELECT COUNT(*) FROM users u WHERE u.school_id = sc.id AND u.role = 'admin') AS admins_count,
		       (SELECT COUNT(*) FROM users u WHERE u.school_id = sc.id AND u.role = 'guru') AS teachers_count,
		       (SELECT COUNT(*) FROM exams e WHERE e.school_id = sc.id) AS exams_count,
		       (sc.expired_at IS NOT NULL AND sc.expired_at < NOW()) AS is_expired
		FROM schools sc
		WHERE %s
		ORDER BY sc.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.School, 0)
	for rows.Next() {
		var s domain.School
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Code, &s.Address, &s.Phone, &s.Email,
			&s.IsActive, &s.MaxStudents, &s.ExpiredAt, &s.CreatedAt, &s.UpdatedAt,
			&s.StudentsCount, &s.AdminsCount, &s.TeachersCount, &s.ExamsCount, &s.IsExpired,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func (r *SuperAdminRepository) ListAllSchools(ctx context.Context) ([]domain.SchoolSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, code, is_active
		FROM schools
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.SchoolSummary, 0)
	for rows.Next() {
		var s domain.SchoolSummary
		if err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.IsActive); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *SuperAdminRepository) FindSchoolByID(ctx context.Context, id int64) (*domain.School, error) {
	var s domain.School
	err := r.pool.QueryRow(ctx, `
		SELECT sc.id, sc.name, sc.code, sc.address, sc.phone, sc.email,
		       sc.is_active, sc.max_students, sc.expired_at, sc.created_at, sc.updated_at,
		       (SELECT COUNT(*) FROM students st WHERE st.school_id = sc.id) AS students_count,
		       (SELECT COUNT(*) FROM users u WHERE u.school_id = sc.id AND u.role = 'admin') AS admins_count,
		       (SELECT COUNT(*) FROM users u WHERE u.school_id = sc.id AND u.role = 'guru') AS teachers_count,
		       (SELECT COUNT(*) FROM exams e WHERE e.school_id = sc.id) AS exams_count,
		       (sc.expired_at IS NOT NULL AND sc.expired_at < NOW()) AS is_expired
		FROM schools sc
		WHERE sc.id = $1
		LIMIT 1
	`, id).Scan(
		&s.ID, &s.Name, &s.Code, &s.Address, &s.Phone, &s.Email,
		&s.IsActive, &s.MaxStudents, &s.ExpiredAt, &s.CreatedAt, &s.UpdatedAt,
		&s.StudentsCount, &s.AdminsCount, &s.TeachersCount, &s.ExamsCount, &s.IsExpired,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SuperAdminRepository) SchoolExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schools WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (r *SuperAdminRepository) SchoolCodeExists(ctx context.Context, code string, excludeID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM schools WHERE code IS NOT NULL AND LOWER(code) = LOWER($1) AND id <> $2)
	`, strings.TrimSpace(code), excludeID).Scan(&exists)
	return exists, err
}

func (r *SuperAdminRepository) CreateSchool(ctx context.Context, in SchoolInput) (*domain.School, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var schoolID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO schools (name, code, address, phone, email, is_active, max_students, expired_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, strings.TrimSpace(in.Name), in.Code, in.Address, in.Phone, in.Email, in.IsActive, in.MaxStudents, in.ExpiredAt).Scan(&schoolID)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO settings (school_id, app_name, enable_min_time_submit, min_time_submit, enable_auto_block, enable_auto_refresh_token, auto_refresh_token_time)
		VALUES ($1, $2, FALSE, 0, FALSE, FALSE, 15)
	`, schoolID, strings.TrimSpace(in.Name)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.FindSchoolByID(ctx, schoolID)
}

func (r *SuperAdminRepository) UpdateSchool(ctx context.Context, id int64, in SchoolInput) (*domain.School, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE schools
		SET name = $1, code = $2, address = $3, phone = $4, email = $5,
		    is_active = $6, max_students = $7, expired_at = $8, updated_at = NOW()
		WHERE id = $9
	`, strings.TrimSpace(in.Name), in.Code, in.Address, in.Phone, in.Email, in.IsActive, in.MaxStudents, in.ExpiredAt, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.FindSchoolByID(ctx, id)
}

func (r *SuperAdminRepository) DeleteSchool(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM schools WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- SCHOOL ADMINS (USERS role='admin') ---

func (r *SuperAdminRepository) ListSchoolAdmins(ctx context.Context, q string, schoolID *int64, page, perPage int) ([]domain.User, int64, error) {
	where := []string{"u.role = 'admin'"}
	args := []any{}
	idx := 1

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("(u.name ILIKE $%d OR u.email ILIKE $%d OR sc.name ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		idx++
	}
	if schoolID != nil && *schoolID > 0 {
		where = append(where, fmt.Sprintf("u.school_id = $%d", idx))
		args = append(args, *schoolID)
		idx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM users u
		LEFT JOIN schools sc ON sc.id = u.school_id
		WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT u.id, u.school_id, u.name, u.email, u.role, u.created_at, u.updated_at,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM users u
		LEFT JOIN schools sc ON sc.id = u.school_id
		WHERE %s
		ORDER BY u.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		var scID *int64
		var scName, scCode *string
		var scActive *bool
		if err := rows.Scan(
			&u.ID, &u.SchoolID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt,
			&scID, &scName, &scCode, &scActive,
		); err != nil {
			return nil, 0, err
		}
		if scID != nil && scName != nil {
			u.School = &domain.SchoolSummary{
				ID:       *scID,
				Name:     *scName,
				Code:     scCode,
				IsActive: scActive != nil && *scActive,
			}
		}
		items = append(items, u)
	}
	return items, total, rows.Err()
}

func (r *SuperAdminRepository) FindSchoolAdminByID(ctx context.Context, id int64) (*domain.User, error) {
	var u domain.User
	var scID *int64
	var scName, scCode *string
	var scActive *bool
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.school_id, u.name, u.email, u.role, u.created_at, u.updated_at,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM users u
		LEFT JOIN schools sc ON sc.id = u.school_id
		WHERE u.id = $1 AND u.role = 'admin'
		LIMIT 1
	`, id).Scan(
		&u.ID, &u.SchoolID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt,
		&scID, &scName, &scCode, &scActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if scID != nil && scName != nil {
		u.School = &domain.SchoolSummary{
			ID:       *scID,
			Name:     *scName,
			Code:     scCode,
			IsActive: scActive != nil && *scActive,
		}
	}
	return &u, nil
}

func (r *SuperAdminRepository) CreateSchoolAdmin(ctx context.Context, schoolID int64, name, email, passwordHash string) (*domain.User, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (school_id, name, email, role, password)
		VALUES ($1, $2, $3, 'admin', $4)
		RETURNING id
	`, schoolID, strings.TrimSpace(name), strings.TrimSpace(email), passwordHash).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.FindSchoolAdminByID(ctx, id)
}

func (r *SuperAdminRepository) UpdateSchoolAdmin(ctx context.Context, id, schoolID int64, name, email string, passwordHash *string) (*domain.User, error) {
	var err error
	var tagRows int64
	if passwordHash != nil {
		tag, execErr := r.pool.Exec(ctx, `
			UPDATE users SET school_id = $1, name = $2, email = $3, password = $4, updated_at = NOW()
			WHERE id = $5 AND role = 'admin'
		`, schoolID, strings.TrimSpace(name), strings.TrimSpace(email), *passwordHash, id)
		err = execErr
		tagRows = tag.RowsAffected()
	} else {
		tag, execErr := r.pool.Exec(ctx, `
			UPDATE users SET school_id = $1, name = $2, email = $3, updated_at = NOW()
			WHERE id = $4 AND role = 'admin'
		`, schoolID, strings.TrimSpace(name), strings.TrimSpace(email), id)
		err = execErr
		tagRows = tag.RowsAffected()
	}
	if err != nil {
		return nil, err
	}
	if tagRows == 0 {
		return nil, ErrNotFound
	}
	return r.FindSchoolAdminByID(ctx, id)
}

func (r *SuperAdminRepository) DeleteSchoolAdmin(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND role = 'admin'`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
