package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"cbt-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type QuestionFilter struct {
	SchoolID        int64
	Q               string
	LessonID        *int64
	ClassroomFilter string // "", "general", or numeric classroom_id
	Type            string
	Difficulty      string
	AllowedLessons  []int64
	Page            int
	PerPage         int
}

type QuestionRepository struct {
	pool *pgxpool.Pool
}

func NewQuestionRepository(pool *pgxpool.Pool) *QuestionRepository {
	return &QuestionRepository{pool: pool}
}

func (r *QuestionRepository) LessonBelongsToSchool(ctx context.Context, schoolID, lessonID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lessons WHERE id = $1 AND school_id = $2)`, lessonID, schoolID).Scan(&ok)
	return ok, err
}

func (r *QuestionRepository) ClassroomBelongsToSchool(ctx context.Context, schoolID, classroomID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM classrooms WHERE id = $1 AND school_id = $2)`, classroomID, schoolID).Scan(&ok)
	return ok, err
}

func (r *QuestionRepository) List(ctx context.Context, f QuestionFilter) ([]domain.Question, int64, error) {
	where := []string{"q.school_id = $1"}
	args := []any{f.SchoolID}
	idx := 2

	if strings.TrimSpace(f.Q) != "" {
		where = append(where, fmt.Sprintf("q.question ILIKE $%d", idx))
		args = append(args, "%"+strings.TrimSpace(f.Q)+"%")
		idx++
	}
	if f.AllowedLessons != nil {
		where = append(where, fmt.Sprintf("q.lesson_id = ANY($%d)", idx))
		args = append(args, f.AllowedLessons)
		idx++
	}
	if f.LessonID != nil && *f.LessonID > 0 {
		where = append(where, fmt.Sprintf("q.lesson_id = $%d", idx))
		args = append(args, *f.LessonID)
		idx++
	}
	switch strings.TrimSpace(f.ClassroomFilter) {
	case "general":
		where = append(where, "q.classroom_id IS NULL")
	case "":
	default:
		where = append(where, fmt.Sprintf("q.classroom_id = $%d", idx))
		args = append(args, f.ClassroomFilter)
		idx++
	}
	if strings.TrimSpace(f.Type) != "" {
		where = append(where, fmt.Sprintf("q.type = $%d", idx))
		args = append(args, strings.TrimSpace(f.Type))
		idx++
	}
	if strings.TrimSpace(f.Difficulty) != "" {
		where = append(where, fmt.Sprintf("q.difficulty = $%d", idx))
		args = append(args, strings.TrimSpace(f.Difficulty))
		idx++
	}

	whereClause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM questions q WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.PerPage
	args = append(args, f.PerPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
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
		WHERE %s
		ORDER BY q.id DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1), args...)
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

func (r *QuestionRepository) FindByID(ctx context.Context, schoolID, id int64) (*domain.Question, error) {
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
		WHERE q.id = $1 AND q.school_id = $2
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
	return scanQuestionRow(rows)
}

func (r *QuestionRepository) FindByIDs(ctx context.Context, schoolID int64, ids []int64, allowedLessons []int64) ([]domain.Question, error) {
	if len(ids) == 0 {
		return []domain.Question{}, nil
	}
	query := `
		SELECT id, school_id, lesson_id, classroom_id, type, difficulty, kompetensi,
		       question, image,
		       option_1, option_1_image,
		       option_2, option_2_image,
		       option_3, option_3_image,
		       option_4, option_4_image,
		       option_5, option_5_image,
		       answer, created_at, updated_at
		FROM questions
		WHERE school_id = $1 AND id = ANY($2)
	`
	args := []any{schoolID, ids}
	if allowedLessons != nil {
		query += ` AND lesson_id = ANY($3)`
		args = append(args, allowedLessons)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Question, 0)
	for rows.Next() {
		var q domain.Question
		var rawAns []byte
		if err := rows.Scan(
			&q.ID, &q.SchoolID, &q.LessonID, &q.ClassroomID, &q.Type, &q.Difficulty, &q.Kompetensi,
			&q.Question, &q.Image,
			&q.Option1, &q.Option1Image,
			&q.Option2, &q.Option2Image,
			&q.Option3, &q.Option3Image,
			&q.Option4, &q.Option4Image,
			&q.Option5, &q.Option5Image,
			&rawAns, &q.CreatedAt, &q.UpdatedAt,
		); err != nil {
			return nil, err
		}
		q.Answer = json.RawMessage(rawAns)
		out = append(out, q)
	}
	return out, rows.Err()
}

func (r *QuestionRepository) Create(ctx context.Context, q *domain.Question) (*domain.Question, error) {
	ansBytes := q.Answer
	if len(ansBytes) == 0 {
		ansBytes = json.RawMessage(`[]`)
	}
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO questions (
			school_id, lesson_id, classroom_id, type, difficulty, kompetensi, question, image,
			option_1, option_1_image, option_2, option_2_image,
			option_3, option_3_image, option_4, option_4_image,
			option_5, option_5_image, answer
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			$9, $10, $11, $12,
			$13, $14, $15, $16,
			$17, $18, $19::jsonb
		)
		RETURNING id
	`,
		q.SchoolID, q.LessonID, q.ClassroomID, q.Type, q.Difficulty, q.Kompetensi, q.Question, q.Image,
		q.Option1, q.Option1Image, q.Option2, q.Option2Image,
		q.Option3, q.Option3Image, q.Option4, q.Option4Image,
		q.Option5, q.Option5Image, string(ansBytes),
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, q.SchoolID, id)
}

func (r *QuestionRepository) Update(ctx context.Context, q *domain.Question) (*domain.Question, error) {
	ansBytes := q.Answer
	if len(ansBytes) == 0 {
		ansBytes = json.RawMessage(`[]`)
	}
	tag, err := r.pool.Exec(ctx, `
		UPDATE questions SET
			lesson_id = $1, classroom_id = $2, type = $3, difficulty = $4, kompetensi = $5,
			question = $6, image = $7,
			option_1 = $8, option_1_image = $9,
			option_2 = $10, option_2_image = $11,
			option_3 = $12, option_3_image = $13,
			option_4 = $14, option_4_image = $15,
			option_5 = $16, option_5_image = $17,
			answer = $18::jsonb, updated_at = NOW()
		WHERE id = $19 AND school_id = $20
	`,
		q.LessonID, q.ClassroomID, q.Type, q.Difficulty, q.Kompetensi, q.Question, q.Image,
		q.Option1, q.Option1Image, q.Option2, q.Option2Image,
		q.Option3, q.Option3Image, q.Option4, q.Option4Image,
		q.Option5, q.Option5Image, string(ansBytes), q.ID, q.SchoolID,
	)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.FindByID(ctx, q.SchoolID, q.ID)
}

func (r *QuestionRepository) DeleteByIDs(ctx context.Context, schoolID int64, ids []int64, allowedLessons []int64) error {
	if len(ids) == 0 {
		return nil
	}
	query := `DELETE FROM questions WHERE school_id = $1 AND id = ANY($2)`
	args := []any{schoolID, ids}
	if allowedLessons != nil {
		query += ` AND lesson_id = ANY($3)`
		args = append(args, allowedLessons)
	}
	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanQuestionRow(rows pgx.Rows) (*domain.Question, error) {
	var q domain.Question
	var rawAns []byte
	var lessonID *int64
	var lessonTitle *string
	var classID *int64
	var classTitle *string

	if err := rows.Scan(
		&q.ID, &q.SchoolID, &q.LessonID, &q.ClassroomID, &q.Type, &q.Difficulty, &q.Kompetensi,
		&q.Question, &q.Image,
		&q.Option1, &q.Option1Image,
		&q.Option2, &q.Option2Image,
		&q.Option3, &q.Option3Image,
		&q.Option4, &q.Option4Image,
		&q.Option5, &q.Option5Image,
		&rawAns, &q.CreatedAt, &q.UpdatedAt,
		&lessonID, &lessonTitle,
		&classID, &classTitle,
	); err != nil {
		return nil, err
	}

	if len(rawAns) > 0 {
		q.Answer = json.RawMessage(rawAns)
	} else {
		q.Answer = json.RawMessage(`[]`)
	}
	if lessonID != nil && lessonTitle != nil {
		q.Lesson = &domain.Lesson{ID: *lessonID, SchoolID: q.SchoolID, Title: *lessonTitle}
	}
	if classID != nil && classTitle != nil {
		q.Classroom = &domain.Classroom{ID: *classID, SchoolID: q.SchoolID, Title: *classTitle}
	}
	return &q, nil
}
