package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"cbt-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MasterRepository struct {
	pool *pgxpool.Pool
}

func NewMasterRepository(pool *pgxpool.Pool) *MasterRepository {
	return &MasterRepository{pool: pool}
}

// --- LESSONS ---

func (r *MasterRepository) ListLessons(ctx context.Context, q string, page, perPage int, allowedIDs []int64) ([]domain.Lesson, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	argIdx := 1

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("title ILIKE $%d", argIdx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		argIdx++
	}
	if allowedIDs != nil {
		where = append(where, fmt.Sprintf("id = ANY($%d)", argIdx))
		args = append(args, allowedIDs)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM lessons WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, title, created_at, updated_at
		FROM lessons
		WHERE %s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Lesson, 0)
	for rows.Next() {
		var l domain.Lesson
		if err := rows.Scan(&l.ID, &l.Title, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, l)
	}
	return items, total, rows.Err()
}

func (r *MasterRepository) ListAllLessons(ctx context.Context) ([]domain.Lesson, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, created_at, updated_at FROM lessons ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Lesson, 0)
	for rows.Next() {
		var l domain.Lesson
		if err := rows.Scan(&l.ID, &l.Title, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}

func (r *MasterRepository) LessonTitleExists(ctx context.Context, title string, excludeID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lessons WHERE LOWER(title) = LOWER($1) AND id <> $2)`, strings.TrimSpace(title), excludeID).Scan(&exists)
	return exists, err
}

func (r *MasterRepository) CreateLesson(ctx context.Context, title string) (*domain.Lesson, error) {
	var l domain.Lesson
	err := r.pool.QueryRow(ctx, `
		INSERT INTO lessons (title) VALUES ($1)
		RETURNING id, title, created_at, updated_at
	`, strings.TrimSpace(title)).Scan(&l.ID, &l.Title, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *MasterRepository) UpdateLesson(ctx context.Context, id int64, title string) (*domain.Lesson, error) {
	var l domain.Lesson
	err := r.pool.QueryRow(ctx, `
		UPDATE lessons SET title = $1, updated_at = NOW() WHERE id = $2
		RETURNING id, title, created_at, updated_at
	`, strings.TrimSpace(title), id).Scan(&l.ID, &l.Title, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *MasterRepository) DeleteLesson(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM lessons WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- CLASSROOMS ---

func (r *MasterRepository) ListClassrooms(ctx context.Context, q string, page, perPage int) ([]domain.Classroom, int64, error) {
	where := "1=1"
	args := []any{}
	argIdx := 1

	if strings.TrimSpace(q) != "" {
		where = fmt.Sprintf("title ILIKE $%d", argIdx)
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		argIdx++
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM classrooms WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, title, created_at, updated_at
		FROM classrooms
		WHERE %s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d
	`, where, argIdx, argIdx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Classroom, 0)
	for rows.Next() {
		var c domain.Classroom
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func (r *MasterRepository) ListAllClassrooms(ctx context.Context) ([]domain.Classroom, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, created_at, updated_at FROM classrooms ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Classroom, 0)
	for rows.Next() {
		var c domain.Classroom
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *MasterRepository) GetFirstClassroomTitle(ctx context.Context) string {
	var title string
	if err := r.pool.QueryRow(ctx, `SELECT title FROM classrooms ORDER BY id ASC LIMIT 1`).Scan(&title); err != nil {
		return "X IPA 1"
	}
	return title
}

func (r *MasterRepository) ClassroomTitleExists(ctx context.Context, title string, excludeID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM classrooms WHERE LOWER(title) = LOWER($1) AND id <> $2)`, strings.TrimSpace(title), excludeID).Scan(&exists)
	return exists, err
}

func (r *MasterRepository) FindClassroomByTitle(ctx context.Context, title string) (*domain.Classroom, error) {
	var c domain.Classroom
	err := r.pool.QueryRow(ctx, `SELECT id, title, created_at, updated_at FROM classrooms WHERE LOWER(title) = LOWER($1) LIMIT 1`, strings.TrimSpace(title)).
		Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *MasterRepository) CreateClassroom(ctx context.Context, title string) (*domain.Classroom, error) {
	var c domain.Classroom
	err := r.pool.QueryRow(ctx, `
		INSERT INTO classrooms (title) VALUES ($1)
		RETURNING id, title, created_at, updated_at
	`, strings.TrimSpace(title)).Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *MasterRepository) UpdateClassroom(ctx context.Context, id int64, title string) (*domain.Classroom, error) {
	var c domain.Classroom
	err := r.pool.QueryRow(ctx, `
		UPDATE classrooms SET title = $1, updated_at = NOW() WHERE id = $2
		RETURNING id, title, created_at, updated_at
	`, strings.TrimSpace(title), id).Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *MasterRepository) DeleteClassroom(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM classrooms WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- TEACHERS (USERS role='guru') ---

func (r *MasterRepository) ListTeachers(ctx context.Context, q string, page, perPage int) ([]domain.User, int64, error) {
	where := []string{"role = 'guru'"}
	args := []any{}
	argIdx := 1

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		WHERE %s
		ORDER BY id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	userIDs := make([]int64, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		u.Lessons = []domain.Lesson{}
		users = append(users, u)
		userIDs = append(userIDs, u.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if len(userIDs) > 0 {
		lessonMap, err := r.loadLessonsForUsers(ctx, userIDs)
		if err != nil {
			return nil, 0, err
		}
		for i := range users {
			if ls, ok := lessonMap[users[i].ID]; ok {
				users[i].Lessons = ls
			}
		}
	}

	return users, total, nil
}

func (r *MasterRepository) loadLessonsForUsers(ctx context.Context, userIDs []int64) (map[int64][]domain.Lesson, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT lu.user_id, l.id, l.title, l.created_at, l.updated_at
		FROM lesson_user lu
		JOIN lessons l ON l.id = lu.lesson_id
		WHERE lu.user_id = ANY($1)
		ORDER BY l.title ASC
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64][]domain.Lesson)
	for rows.Next() {
		var uid int64
		var l domain.Lesson
		if err := rows.Scan(&uid, &l.ID, &l.Title, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		result[uid] = append(result[uid], l)
	}
	return result, rows.Err()
}

func (r *MasterRepository) CreateTeacher(ctx context.Context, name, email, passwordHash string, lessonIDs []int64) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u domain.User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, role, password)
		VALUES ($1, $2, 'guru', $3)
		RETURNING id, name, email, role, created_at, updated_at
	`, strings.TrimSpace(name), strings.TrimSpace(email), passwordHash).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}

	for _, lid := range lessonIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO lesson_user (lesson_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, lid, u.ID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	lessonsMap, err := r.loadLessonsForUsers(ctx, []int64{u.ID})
	if err == nil {
		u.Lessons = lessonsMap[u.ID]
	}
	return &u, nil
}

func (r *MasterRepository) UpdateTeacher(ctx context.Context, id int64, name, email string, passwordHash *string, lessonIDs []int64) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var u domain.User
	if passwordHash != nil {
		err = tx.QueryRow(ctx, `
			UPDATE users SET name = $1, email = $2, password = $3, updated_at = NOW()
			WHERE id = $4 AND role = 'guru'
			RETURNING id, name, email, role, created_at, updated_at
		`, strings.TrimSpace(name), strings.TrimSpace(email), *passwordHash, id).
			Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	} else {
		err = tx.QueryRow(ctx, `
			UPDATE users SET name = $1, email = $2, updated_at = NOW()
			WHERE id = $3 AND role = 'guru'
			RETURNING id, name, email, role, created_at, updated_at
		`, strings.TrimSpace(name), strings.TrimSpace(email), id).
			Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM lesson_user WHERE user_id = $1`, id); err != nil {
		return nil, err
	}
	for _, lid := range lessonIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO lesson_user (lesson_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, lid, id); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	lessonsMap, err := r.loadLessonsForUsers(ctx, []int64{u.ID})
	if err == nil {
		u.Lessons = lessonsMap[u.ID]
	}
	return &u, nil
}

func (r *MasterRepository) DeleteTeacher(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND role = 'guru'`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- STUDENTS ---

func (r *MasterRepository) ListStudents(ctx context.Context, q string, classroomID *int64, page, perPage int) ([]domain.Student, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	argIdx := 1

	if strings.TrimSpace(q) != "" {
		where = append(where, fmt.Sprintf("(s.name ILIKE $%d OR s.nisn ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		argIdx++
	}
	if classroomID != nil && *classroomID > 0 {
		where = append(where, fmt.Sprintf("s.classroom_id = $%d", argIdx))
		args = append(args, *classroomID)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM students s WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT s.id, s.classroom_id, s.nisn, s.name, s.gender, s.created_at, s.updated_at,
		       c.id, c.title, c.created_at, c.updated_at
		FROM students s
		JOIN classrooms c ON c.id = s.classroom_id
		WHERE %s
		ORDER BY s.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Student, 0)
	for rows.Next() {
		var st domain.Student
		var cl domain.Classroom
		if err := rows.Scan(
			&st.ID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &st.CreatedAt, &st.UpdatedAt,
			&cl.ID, &cl.Title, &cl.CreatedAt, &cl.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		st.Classroom = &cl
		items = append(items, st)
	}
	return items, total, rows.Err()
}

func (r *MasterRepository) StudentNISNExists(ctx context.Context, nisn string, excludeID int64) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM students WHERE nisn = $1 AND id <> $2)`, strings.TrimSpace(nisn), excludeID).Scan(&exists)
	return exists, err
}

func (r *MasterRepository) CreateStudent(ctx context.Context, classroomID int64, nisn, name, password, gender string) (*domain.Student, error) {
	var st domain.Student
	err := r.pool.QueryRow(ctx, `
		INSERT INTO students (classroom_id, nisn, name, password, gender)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, classroom_id, nisn, name, gender, created_at, updated_at
	`, classroomID, strings.TrimSpace(nisn), strings.TrimSpace(name), password, strings.ToUpper(strings.TrimSpace(gender))).
		Scan(&st.ID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *MasterRepository) UpdateStudent(ctx context.Context, id, classroomID int64, nisn, name string, password *string, gender string) (*domain.Student, error) {
	var st domain.Student
	var err error
	if password != nil && *password != "" {
		err = r.pool.QueryRow(ctx, `
			UPDATE students SET classroom_id = $1, nisn = $2, name = $3, password = $4, gender = $5, updated_at = NOW()
			WHERE id = $6
			RETURNING id, classroom_id, nisn, name, gender, created_at, updated_at
		`, classroomID, strings.TrimSpace(nisn), strings.TrimSpace(name), *password, strings.ToUpper(strings.TrimSpace(gender)), id).
			Scan(&st.ID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &st.CreatedAt, &st.UpdatedAt)
	} else {
		err = r.pool.QueryRow(ctx, `
			UPDATE students SET classroom_id = $1, nisn = $2, name = $3, gender = $4, updated_at = NOW()
			WHERE id = $5
			RETURNING id, classroom_id, nisn, name, gender, created_at, updated_at
		`, classroomID, strings.TrimSpace(nisn), strings.TrimSpace(name), strings.ToUpper(strings.TrimSpace(gender)), id).
			Scan(&st.ID, &st.ClassroomID, &st.NISN, &st.Name, &st.Gender, &st.CreatedAt, &st.UpdatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *MasterRepository) DeleteStudent(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM students WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
