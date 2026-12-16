package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"cbt-backend/internal/config"
	"cbt-backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	loadLessonTitle  = "[LOADTEST] Simulasi CBT"
	loadClassTitle   = "[LOADTEST] Kelas Simulasi"
	loadExamTitle    = "[LOADTEST] Ujian Simulasi 500 Siswa"
	loadSessionTitle = "[LOADTEST] Sesi Simulasi 500 Siswa"
	loadNISNPrefix   = "LOADTEST_"
	loadKompetensi   = "LOADTEST"
)

func main() {
	count := flag.Int("count", 500, "jumlah siswa dummy loadtest")
	token := flag.String("token", "LOAD50", "token 6 karakter untuk sesi ujian loadtest")
	resetOnly := flag.Bool("reset", false, "hanya reset grades/answers/session_id untuk sesi loadtest")
	cleanup := flag.Bool("cleanup", false, "hapus seluruh data loadtest dari database")
	flag.Parse()

	normToken := strings.ToUpper(strings.TrimSpace(*token))
	if len(normToken) == 0 || len(normToken) > 6 {
		log.Fatalf("token harus 1..6 karakter (saat ini: %q)", normToken)
	}

	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate db: %v", err)
	}
	if err := database.SeedDefault(ctx, pool, cfg.AppName); err != nil {
		log.Fatalf("seed default: %v", err)
	}

	if *cleanup {
		if err := runCleanup(ctx, pool); err != nil {
			log.Fatalf("cleanup loadtest: %v", err)
		}
		fmt.Println("Cleanup data loadtest selesai.")
		return
	}

	if *resetOnly {
		if err := runReset(ctx, pool, normToken); err != nil {
			log.Fatalf("reset loadtest: %v", err)
		}
		fmt.Printf("Reset state ujian loadtest selesai (token aktif: %s).\n", normToken)
		return
	}

	if *count <= 0 {
		log.Fatalf("-count harus > 0")
	}

	if err := runSetup(ctx, pool, *count, normToken); err != nil {
		log.Fatalf("setup loadtest: %v", err)
	}
}

func runSetup(ctx context.Context, pool *pgxpool.Pool, count int, token string) error {
	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM schools ORDER BY id ASC LIMIT 1`).Scan(&schoolID); err != nil {
		return fmt.Errorf("default school not found: %w", err)
	}

	var minSubmit bool
	var autoRefresh bool
	if err := pool.QueryRow(ctx, `SELECT enable_min_time_submit, enable_auto_refresh_token FROM settings WHERE school_id = $1 LIMIT 1`, schoolID).Scan(&minSubmit, &autoRefresh); err == nil {
		if minSubmit {
			log.Println("PERINGATAN: settings.enable_min_time_submit=TRUE; submit cepat di k6 dapat menerima 422 MIN_SUBMIT_TIME.")
		}
		if autoRefresh {
			log.Println("CATATAN: settings.enable_auto_refresh_token=TRUE; pastikan interval refresh cukup panjang selama durasi test.")
		}
	}

	lessonID, err := ensureLesson(ctx, pool, schoolID)
	if err != nil {
		return err
	}
	classroomID, err := ensureClassroom(ctx, pool, schoolID)
	if err != nil {
		return err
	}
	questionIDs, err := ensureQuestions(ctx, pool, schoolID, lessonID, classroomID)
	if err != nil {
		return err
	}
	examID, err := ensureExam(ctx, pool, schoolID, lessonID, classroomID, questionIDs)
	if err != nil {
		return err
	}
	sessionID, err := ensureSession(ctx, pool, schoolID, examID, token)
	if err != nil {
		return err
	}
	studentIDs, createdStudents, err := ensureStudents(ctx, pool, schoolID, classroomID, count)
	if err != nil {
		return err
	}
	enrolledCount, err := ensureEnrolled(ctx, pool, examID, sessionID, studentIDs)
	if err != nil {
		return err
	}

	if err := clearSessionProgress(ctx, pool, sessionID); err != nil {
		return err
	}

	fmt.Printf("Setup loadtest siap:\n")
	fmt.Printf("  - Siswa       : %d total (%d baru, %s0001..%s%04d, password: password123)\n", len(studentIDs), createdStudents, loadNISNPrefix, loadNISNPrefix, count)
	fmt.Printf("  - Soal        : %d soal pada mapel %q\n", len(questionIDs), loadLessonTitle)
	fmt.Printf("  - Sesi Ujian  : id=%d (%s), token=%s, peserta terdaftar=%d\n", sessionID, loadSessionTitle, token, enrolledCount)
	return nil
}

func runReset(ctx context.Context, pool *pgxpool.Pool, token string) error {
	var sessionID int64
	err := pool.QueryRow(ctx, `SELECT id FROM exam_sessions WHERE title = $1 ORDER BY id DESC LIMIT 1`, loadSessionTitle).Scan(&sessionID)
	if err != nil {
		return fmt.Errorf("sesi %q belum ada, jalankan -setup terlebih dahulu: %w", loadSessionTitle, err)
	}

	now := time.Now()
	if _, err := pool.Exec(ctx, `
		UPDATE exam_sessions
		SET token = $1, token_last_refreshed_at = NOW(), start_time = $2, end_time = $3, updated_at = NOW()
		WHERE id = $4
	`, token, now.Add(-10*time.Minute), now.Add(6*time.Hour), sessionID); err != nil {
		return err
	}

	return clearSessionProgress(ctx, pool, sessionID)
}

func clearSessionProgress(ctx context.Context, pool *pgxpool.Pool, sessionID int64) error {
	if _, err := pool.Exec(ctx, `DELETE FROM answers WHERE exam_session_id = $1`, sessionID); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM grades WHERE exam_session_id = $1`, sessionID); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `UPDATE students SET session_id = NULL WHERE nisn LIKE $1`, loadNISNPrefix+"%"); err != nil {
		return err
	}
	return nil
}

func runCleanup(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `DELETE FROM exam_sessions WHERE title = $1`, loadSessionTitle); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM exams WHERE title = $1`, loadExamTitle); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM questions WHERE kompetensi = $1`, loadKompetensi); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM students WHERE nisn LIKE $1`, loadNISNPrefix+"%"); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM classrooms WHERE title = $1`, loadClassTitle); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM lessons WHERE title = $1`, loadLessonTitle); err != nil {
		return err
	}
	return nil
}

func ensureLesson(ctx context.Context, pool *pgxpool.Pool, schoolID int64) (int64, error) {
	var id int64
	if err := pool.QueryRow(ctx, `SELECT id FROM lessons WHERE school_id = $1 AND title = $2 LIMIT 1`, schoolID, loadLessonTitle).Scan(&id); err == nil {
		return id, nil
	}
	if err := pool.QueryRow(ctx, `INSERT INTO lessons (school_id, title) VALUES ($1, $2) RETURNING id`, schoolID, loadLessonTitle).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func ensureClassroom(ctx context.Context, pool *pgxpool.Pool, schoolID int64) (int64, error) {
	var id int64
	if err := pool.QueryRow(ctx, `SELECT id FROM classrooms WHERE school_id = $1 AND title = $2 LIMIT 1`, schoolID, loadClassTitle).Scan(&id); err == nil {
		return id, nil
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classrooms (school_id, title) VALUES ($1, $2) RETURNING id`, schoolID, loadClassTitle).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func ensureQuestions(ctx context.Context, pool *pgxpool.Pool, schoolID, lessonID, classroomID int64) ([]int64, error) {
	type qSpec struct {
		qType    string
		question string
		opts     [5]string
		answer   any
	}
	specs := []qSpec{
		{qType: "pg", question: "<p>[LOADTEST 1] Ibu kota Indonesia saat ini adalah...</p>", opts: [5]string{"Jakarta", "Bandung", "Surabaya", "Medan", "Makassar"}, answer: []string{"1"}},
		{qType: "pg", question: "<p>[LOADTEST 2] Hasil dari $5 \\times 6 = \\dots$</p>", opts: [5]string{"25", "30", "35", "40", "45"}, answer: []string{"2"}},
		{qType: "pg", question: "<p>[LOADTEST 3] Protokol web terenkripsi menggunakan...</p>", opts: [5]string{"HTTP", "FTP", "HTTPS", "SMTP", "POP3"}, answer: []string{"3"}},
		{qType: "pg", question: "<p>[LOADTEST 4] Bahasa pemrograman backend sistem CBT ini adalah...</p>", opts: [5]string{"PHP", "Python", "Ruby", "Go", "Perl"}, answer: []string{"4"}},
		{qType: "pg_kompleks", question: "<p>[LOADTEST 5] Pilih bilangan prima di bawah ini:</p>", opts: [5]string{"2", "4", "5", "9", "11"}, answer: []string{"1", "3", "5"}},
		{qType: "pg_kompleks", question: "<p>[LOADTEST 6] Pilih perangkat input komputer:</p>", opts: [5]string{"Keyboard", "Monitor", "Mouse", "Printer", ""}, answer: []string{"1", "3"}},
		{qType: "benar_salah", question: "<p>[LOADTEST 7] PostgreSQL adalah sistem manajemen basis data relasional.</p>", answer: []string{"benar"}},
		{qType: "benar_salah", question: "<p>[LOADTEST 8] CPU adalah memori volatil sementara.</p>", answer: []string{"salah"}},
		{qType: "menjodohkan", question: "<p>[LOADTEST 9] Pasangkan istilah dengan artinya:</p>", answer: []map[string]string{
			{"premis": "CPU", "respon": "Processor"},
			{"premis": "RAM", "respon": "Memori"},
		}},
		{qType: "isian", question: "<p>[LOADTEST 10] Kepanjangan dari CBT adalah Computer Based ...</p>", answer: []string{"Test"}},
	}

	var ids []int64
	for _, s := range specs {
		var id int64
		err := pool.QueryRow(ctx, `
			SELECT id FROM questions WHERE lesson_id = $1 AND kompetensi = $2 AND question = $3 LIMIT 1
		`, lessonID, loadKompetensi, s.question).Scan(&id)
		if err == nil {
			ids = append(ids, id)
			continue
		}

		ansJSON, err := json.Marshal(s.answer)
		if err != nil {
			return nil, err
		}
		opt := func(v string) any {
			if v == "" {
				return nil
			}
			return v
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO questions (school_id, lesson_id, classroom_id, type, difficulty, kompetensi, question, option_1, option_2, option_3, option_4, option_5, answer)
			VALUES ($1, $2, $3, $4, 'mudah', $5, $6, $7, $8, $9, $10, $11, $12::jsonb)
			RETURNING id
		`, schoolID, lessonID, classroomID, s.qType, loadKompetensi, s.question,
			opt(s.opts[0]), opt(s.opts[1]), opt(s.opts[2]), opt(s.opts[3]), opt(s.opts[4]), string(ansJSON),
		).Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func ensureExam(ctx context.Context, pool *pgxpool.Pool, schoolID, lessonID, classroomID int64, questionIDs []int64) (int64, error) {
	weights := `{"pg":40,"pg_kompleks":20,"benar_salah":20,"menjodohkan":10,"isian":10,"uraian":0}`
	var examID int64
	err := pool.QueryRow(ctx, `SELECT id FROM exams WHERE school_id = $1 AND title = $2 LIMIT 1`, schoolID, loadExamTitle).Scan(&examID)
	if err != nil {
		if err := pool.QueryRow(ctx, `
			INSERT INTO exams (school_id, title, lesson_id, duration, description, random_question, random_answer, show_answer, question_weights)
			VALUES ($1, $2, $3, 90, 'Paket ujian otomatis untuk load test k6 500 siswa', 'Y', 'Y', 'Y', $4::jsonb)
			RETURNING id
		`, schoolID, loadExamTitle, lessonID, weights).Scan(&examID); err != nil {
			return 0, err
		}
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO classroom_exam (classroom_id, exam_id)
		VALUES ($1, $2)
		ON CONFLICT (classroom_id, exam_id) DO NOTHING
	`, classroomID, examID); err != nil {
		return 0, err
	}

	for idx, qid := range questionIDs {
		if _, err := pool.Exec(ctx, `
			INSERT INTO exam_questions (exam_id, question_id, order_number)
			VALUES ($1, $2, $3)
			ON CONFLICT (exam_id, question_id) DO NOTHING
		`, examID, qid, idx+1); err != nil {
			return 0, err
		}
	}
	return examID, nil
}

func ensureSession(ctx context.Context, pool *pgxpool.Pool, schoolID, examID int64, token string) (int64, error) {
	now := time.Now()
	startTime := now.Add(-10 * time.Minute)
	endTime := now.Add(6 * time.Hour)

	var sessionID int64
	err := pool.QueryRow(ctx, `SELECT id FROM exam_sessions WHERE title = $1 AND exam_id = $2 LIMIT 1`, loadSessionTitle, examID).Scan(&sessionID)
	if err == nil {
		_, err = pool.Exec(ctx, `
			UPDATE exam_sessions
			SET token = $1, token_last_refreshed_at = NOW(), start_time = $2, end_time = $3, updated_at = NOW()
			WHERE id = $4
		`, token, startTime, endTime, sessionID)
		return sessionID, err
	}

	if err := pool.QueryRow(ctx, `
		INSERT INTO exam_sessions (school_id, exam_id, title, token, token_last_refreshed_at, start_time, end_time)
		VALUES ($1, $2, $3, $4, NOW(), $5, $6)
		RETURNING id
	`, schoolID, examID, loadSessionTitle, token, startTime, endTime).Scan(&sessionID); err != nil {
		return 0, err
	}
	return sessionID, nil
}

func ensureStudents(ctx context.Context, pool *pgxpool.Pool, schoolID, classroomID int64, count int) ([]int64, int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	ids := make([]int64, 0, count)
	created := 0
	for i := 1; i <= count; i++ {
		nisn := fmt.Sprintf("%s%04d", loadNISNPrefix, i)
		name := fmt.Sprintf("Peserta Loadtest %04d", i)
		gender := "L"
		if i%2 == 0 {
			gender = "P"
		}

		var sid int64
		err := tx.QueryRow(ctx, `SELECT id FROM students WHERE nisn = $1 LIMIT 1`, nisn).Scan(&sid)
		if err != nil {
			if err := tx.QueryRow(ctx, `
				INSERT INTO students (school_id, classroom_id, nisn, name, password, gender)
				VALUES ($1, $2, $3, $4, 'password123', $5)
				RETURNING id
			`, schoolID, classroomID, nisn, name, gender).Scan(&sid); err != nil {
				return nil, created, err
			}
			created++
		}
		ids = append(ids, sid)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, created, err
	}
	return ids, created, nil
}

func ensureEnrolled(ctx context.Context, pool *pgxpool.Pool, examID, sessionID int64, studentIDs []int64) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	enrolled := 0
	for _, sid := range studentIDs {
		var exists bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM exam_groups WHERE exam_session_id = $1 AND student_id = $2)
		`, sessionID, sid).Scan(&exists); err != nil {
			return enrolled, err
		}
		if !exists {
			if _, err := tx.Exec(ctx, `
				INSERT INTO exam_groups (exam_id, exam_session_id, student_id)
				VALUES ($1, $2, $3)
			`, examID, sessionID, sid); err != nil {
				return enrolled, err
			}
		}
		enrolled++
	}

	if err := tx.Commit(ctx); err != nil {
		return enrolled, err
	}
	return enrolled, nil
}
