package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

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

type SuperAdminRepository struct {
	pool *pgxpool.Pool
}

func NewSuperAdminRepository(pool *pgxpool.Pool) *SuperAdminRepository {
	return &SuperAdminRepository{pool: pool}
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

	return map[string]any{
		"total_schools":       totalSchools,
		"active_schools":      activeSchools,
		"inactive_schools":    inactiveSchools,
		"expired_schools":     expiredSchools,
		"total_school_admins": totalAdmins,
		"total_teachers":      totalTeachers,
		"total_students":      totalStudents,
		"schools":             schools,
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
