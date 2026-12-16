package repository

import (
	"context"
	"errors"
	"time"

	"cbt-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("record not found")

type SchoolSubscriptionMeta struct {
	IsActive    bool
	MaxStudents *int
	ExpiredAt   *time.Time
}

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

func (r *AuthRepository) FindUserByEmail(ctx context.Context, email string) (*domain.User, string, error) {
	var u domain.User
	var passwordHash string
	var scID *int64
	var scName, scCode *string
	var scActive *bool

	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.school_id, u.name, u.email, u.role, u.password, u.created_at, u.updated_at,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM users u
		LEFT JOIN schools sc ON sc.id = u.school_id
		WHERE LOWER(u.email) = LOWER($1)
		LIMIT 1
	`, email).Scan(
		&u.ID, &u.SchoolID, &u.Name, &u.Email, &u.Role, &passwordHash, &u.CreatedAt, &u.UpdatedAt,
		&scID, &scName, &scCode, &scActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	if scID != nil && scName != nil {
		active := scActive != nil && *scActive
		u.School = &domain.SchoolSummary{
			ID:       *scID,
			Name:     *scName,
			Code:     scCode,
			IsActive: active,
		}
	}
	return &u, passwordHash, nil
}

func (r *AuthRepository) FindUserByID(ctx context.Context, id int64) (*domain.User, error) {
	var u domain.User
	var scID *int64
	var scName, scCode *string
	var scActive *bool

	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.school_id, u.name, u.email, u.role, u.created_at, u.updated_at,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM users u
		LEFT JOIN schools sc ON sc.id = u.school_id
		WHERE u.id = $1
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
		active := scActive != nil && *scActive
		u.School = &domain.SchoolSummary{
			ID:       *scID,
			Name:     *scName,
			Code:     scCode,
			IsActive: active,
		}
	}
	return &u, nil
}

func (r *AuthRepository) GetTeacherLessonIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `SELECT lesson_id FROM lesson_user WHERE user_id = $1 ORDER BY lesson_id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *AuthRepository) UpdateUserProfile(ctx context.Context, userID int64, name, email string, passwordHash *string) (*domain.User, error) {
	if passwordHash != nil {
		_, err := r.pool.Exec(ctx, `
			UPDATE users SET name = $1, email = $2, password = $3, updated_at = NOW()
			WHERE id = $4
		`, name, email, *passwordHash, userID)
		if err != nil {
			return nil, err
		}
	} else {
		_, err := r.pool.Exec(ctx, `
			UPDATE users SET name = $1, email = $2, updated_at = NOW()
			WHERE id = $3
		`, name, email, userID)
		if err != nil {
			return nil, err
		}
	}
	return r.FindUserByID(ctx, userID)
}

func (r *AuthRepository) UserEmailExistsExcluding(ctx context.Context, email string, excludeUserID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE LOWER(email) = LOWER($1) AND id <> $2)
	`, email, excludeUserID).Scan(&exists)
	return exists, err
}

func (r *AuthRepository) FindStudentByNISN(ctx context.Context, nisn string) (*domain.Student, string, error) {
	var s domain.Student
	var password string
	var sc domain.SchoolSummary

	err := r.pool.QueryRow(ctx, `
		SELECT s.id, s.school_id, s.classroom_id, s.nisn, s.name, s.password, s.gender, s.session_id, s.created_at, s.updated_at,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM students s
		JOIN schools sc ON sc.id = s.school_id
		WHERE s.nisn = $1
		LIMIT 1
	`, nisn).Scan(
		&s.ID, &s.SchoolID, &s.ClassroomID, &s.NISN, &s.Name, &password, &s.Gender, &s.SessionID, &s.CreatedAt, &s.UpdatedAt,
		&sc.ID, &sc.Name, &sc.Code, &sc.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	s.School = &sc
	return &s, password, nil
}

func (r *AuthRepository) FindStudentByID(ctx context.Context, id int64) (*domain.Student, error) {
	var s domain.Student
	var clID *int64
	var clTitle *string
	var sc domain.SchoolSummary

	err := r.pool.QueryRow(ctx, `
		SELECT s.id, s.school_id, s.classroom_id, s.nisn, s.name, s.gender, s.session_id, s.created_at, s.updated_at,
		       c.id, c.title,
		       sc.id, sc.name, sc.code, sc.is_active
		FROM students s
		LEFT JOIN classrooms c ON c.id = s.classroom_id
		JOIN schools sc ON sc.id = s.school_id
		WHERE s.id = $1
		LIMIT 1
	`, id).Scan(
		&s.ID, &s.SchoolID, &s.ClassroomID, &s.NISN, &s.Name, &s.Gender, &s.SessionID, &s.CreatedAt, &s.UpdatedAt,
		&clID, &clTitle,
		&sc.ID, &sc.Name, &sc.Code, &sc.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if clID != nil && clTitle != nil {
		s.Classroom = &domain.Classroom{ID: *clID, SchoolID: s.SchoolID, Title: *clTitle}
	}
	s.School = &sc
	return &s, nil
}

func (r *AuthRepository) GetStudentSessionID(ctx context.Context, studentID int64) (*string, error) {
	var sid *string
	err := r.pool.QueryRow(ctx, `SELECT session_id FROM students WHERE id = $1 LIMIT 1`, studentID).Scan(&sid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return sid, err
}

func (r *AuthRepository) UpdateStudentSessionID(ctx context.Context, studentID int64, sessionID *string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE students SET session_id = $1, updated_at = NOW() WHERE id = $2
	`, sessionID, studentID)
	return err
}

func (r *AuthRepository) GetPublicSetting(ctx context.Context) (*domain.PublicSetting, error) {
	var s domain.PublicSetting
	err := r.pool.QueryRow(ctx, `SELECT app_name, app_logo FROM settings ORDER BY id ASC LIMIT 1`).Scan(&s.AppName, &s.AppLogo)
	if errors.Is(err, pgx.ErrNoRows) {
		return &domain.PublicSetting{AppName: "YUME CBT"}, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *AuthRepository) GetSchoolPublicSetting(ctx context.Context, schoolID int64) (*domain.PublicSetting, error) {
	var s domain.PublicSetting
	err := r.pool.QueryRow(ctx, `SELECT app_name, app_logo FROM settings WHERE school_id = $1 LIMIT 1`, schoolID).Scan(&s.AppName, &s.AppLogo)
	if errors.Is(err, pgx.ErrNoRows) {
		var name string
		if err2 := r.pool.QueryRow(ctx, `SELECT name FROM schools WHERE id = $1 LIMIT 1`, schoolID).Scan(&name); err2 == nil {
			return &domain.PublicSetting{AppName: name}, nil
		}
		return &domain.PublicSetting{AppName: "YUME CBT"}, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *AuthRepository) CountStudents(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM students`).Scan(&count)
	return count, err
}

func (r *AuthRepository) CountStudentsBySchool(ctx context.Context, schoolID int64) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM students WHERE school_id = $1`, schoolID).Scan(&count)
	return count, err
}

func (r *AuthRepository) GetSchoolSubscriptionMeta(ctx context.Context, schoolID int64) (*SchoolSubscriptionMeta, error) {
	var meta SchoolSubscriptionMeta
	err := r.pool.QueryRow(ctx, `
		SELECT is_active, max_students, expired_at
		FROM schools
		WHERE id = $1
		LIMIT 1
	`, schoolID).Scan(&meta.IsActive, &meta.MaxStudents, &meta.ExpiredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &meta, nil
}
