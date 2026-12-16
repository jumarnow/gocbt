package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"cbt-backend/internal/config"
	"cbt-backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type teacherSeed struct {
	Name    string
	Email   string
	Lessons []string
}

type studentSeed struct {
	NISN      string
	Name      string
	Gender    string
	Classroom string
}

type questionSeed struct {
	Lesson     string
	Classroom  string // empty = Umum (NULL)
	Type       string
	Difficulty string
	Kompetensi string
	Question   string
	Options    [5]string
	Answer     any
}

func main() {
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

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM schools ORDER BY id ASC LIMIT 1`).Scan(&schoolID); err != nil {
		log.Fatalf("find default school: %v", err)
	}

	lessonIDs, lCreated, err := seedLessons(ctx, pool, schoolID)
	if err != nil {
		log.Fatalf("seed lessons: %v", err)
	}

	classroomIDs, cCreated, err := seedClassrooms(ctx, pool, schoolID)
	if err != nil {
		log.Fatalf("seed classrooms: %v", err)
	}

	tCreated, err := seedTeachers(ctx, pool, schoolID, lessonIDs)
	if err != nil {
		log.Fatalf("seed teachers: %v", err)
	}

	sCreated, err := seedStudents(ctx, pool, schoolID, classroomIDs)
	if err != nil {
		log.Fatalf("seed students: %v", err)
	}

	qCreated, err := seedQuestions(ctx, pool, schoolID, lessonIDs, classroomIDs)
	if err != nil {
		log.Fatalf("seed questions: %v", err)
	}

	fmt.Printf("Dummy seed selesai: mapel +%d, kelas +%d, guru +%d, peserta +%d, soal +%d\n",
		lCreated, cCreated, tCreated, sCreated, qCreated)
}

func seedLessons(ctx context.Context, pool *pgxpool.Pool, schoolID int64) (map[string]int64, int, error) {
	titles := []string{
		"Matematika",
		"Bahasa Indonesia",
		"Bahasa Inggris",
		"Informatika",
		"Ilmu Pengetahuan Alam",
	}

	ids := make(map[string]int64, len(titles))
	created := 0
	for _, title := range titles {
		var id int64
		err := pool.QueryRow(ctx, `SELECT id FROM lessons WHERE school_id = $1 AND LOWER(title) = LOWER($2) LIMIT 1`, schoolID, title).Scan(&id)
		if err != nil {
			if err := pool.QueryRow(ctx, `INSERT INTO lessons (school_id, title) VALUES ($1, $2) RETURNING id`, schoolID, title).Scan(&id); err != nil {
				return nil, created, err
			}
			created++
		}
		ids[title] = id
	}
	return ids, created, nil
}

func seedClassrooms(ctx context.Context, pool *pgxpool.Pool, schoolID int64) (map[string]int64, int, error) {
	titles := []string{
		"X IPA 1",
		"X IPA 2",
		"XI IPA 1",
		"XI IPS 1",
		"XII IPA 1",
		"XII IPS 1",
	}

	ids := make(map[string]int64, len(titles))
	created := 0
	for _, title := range titles {
		var id int64
		err := pool.QueryRow(ctx, `SELECT id FROM classrooms WHERE school_id = $1 AND LOWER(title) = LOWER($2) LIMIT 1`, schoolID, title).Scan(&id)
		if err != nil {
			if err := pool.QueryRow(ctx, `INSERT INTO classrooms (school_id, title) VALUES ($1, $2) RETURNING id`, schoolID, title).Scan(&id); err != nil {
				return nil, created, err
			}
			created++
		}
		ids[title] = id
	}
	return ids, created, nil
}

func seedTeachers(ctx context.Context, pool *pgxpool.Pool, schoolID int64, lessonIDs map[string]int64) (int, error) {
	teachers := []teacherSeed{
		{Name: "Budi Santoso, S.Pd", Email: "budi@guru.sch.id", Lessons: []string{"Matematika", "Ilmu Pengetahuan Alam"}},
		{Name: "Siti Rahmawati, M.Pd", Email: "siti@guru.sch.id", Lessons: []string{"Bahasa Indonesia", "Bahasa Inggris"}},
		{Name: "Andi Wijaya, S.Kom", Email: "andi@guru.sch.id", Lessons: []string{"Informatika", "Matematika"}},
		{Name: "Dewi Lestari, S.Si", Email: "dewi@guru.sch.id", Lessons: []string{"Ilmu Pengetahuan Alam"}},
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	created := 0
	for _, t := range teachers {
		var userID int64
		err := pool.QueryRow(ctx, `SELECT id FROM users WHERE LOWER(email) = LOWER($1) LIMIT 1`, t.Email).Scan(&userID)
		if err != nil {
			if err := pool.QueryRow(ctx, `
				INSERT INTO users (school_id, name, email, role, password)
				VALUES ($1, $2, $3, 'guru', $4)
				RETURNING id
			`, schoolID, t.Name, t.Email, string(hash)).Scan(&userID); err != nil {
				return created, err
			}
			created++
		}

		for _, lessonTitle := range t.Lessons {
			lid, ok := lessonIDs[lessonTitle]
			if !ok {
				continue
			}
			if _, err := pool.Exec(ctx, `
				INSERT INTO lesson_user (lesson_id, user_id)
				VALUES ($1, $2)
				ON CONFLICT (lesson_id, user_id) DO NOTHING
			`, lid, userID); err != nil {
				return created, err
			}
		}
	}
	return created, nil
}

func seedStudents(ctx context.Context, pool *pgxpool.Pool, schoolID int64, classroomIDs map[string]int64) (int, error) {
	students := []studentSeed{
		{NISN: "20260001", Name: "Ahmad Fauzan", Gender: "L", Classroom: "X IPA 1"},
		{NISN: "20260002", Name: "Nadia Putri Pratama", Gender: "P", Classroom: "X IPA 1"},
		{NISN: "20260003", Name: "Rizky Ramadhan", Gender: "L", Classroom: "X IPA 1"},
		{NISN: "20260004", Name: "Aulia Rahma", Gender: "P", Classroom: "X IPA 2"},
		{NISN: "20260005", Name: "Dimas Saputra", Gender: "L", Classroom: "X IPA 2"},
		{NISN: "20260006", Name: "Salsa Nabila", Gender: "P", Classroom: "X IPA 2"},
		{NISN: "20260007", Name: "Fajar Nugroho", Gender: "L", Classroom: "XI IPA 1"},
		{NISN: "20260008", Name: "Intan Permata Sari", Gender: "P", Classroom: "XI IPA 1"},
		{NISN: "20260009", Name: "Bagas Mahendra", Gender: "L", Classroom: "XI IPA 1"},
		{NISN: "20260010", Name: "Citra Ayu Lestari", Gender: "P", Classroom: "XI IPS 1"},
		{NISN: "20260011", Name: "Hendra Kusuma", Gender: "L", Classroom: "XI IPS 1"},
		{NISN: "20260012", Name: "Melati Puspita", Gender: "P", Classroom: "XI IPS 1"},
		{NISN: "20260013", Name: "Rafi Akbar", Gender: "L", Classroom: "XII IPA 1"},
		{NISN: "20260014", Name: "Zahra Khairunnisa", Gender: "P", Classroom: "XII IPA 1"},
		{NISN: "20260015", Name: "Kevin Setiawan", Gender: "L", Classroom: "XII IPA 1"},
		{NISN: "20260016", Name: "Larasati Dewi", Gender: "P", Classroom: "XII IPS 1"},
		{NISN: "20260017", Name: "Ilham Maulana", Gender: "L", Classroom: "XII IPS 1"},
		{NISN: "20260018", Name: "Putri Maharani", Gender: "P", Classroom: "XII IPS 1"},
	}

	created := 0
	for _, st := range students {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM students WHERE nisn = $1)`, st.NISN).Scan(&exists); err != nil {
			return created, err
		}
		if exists {
			continue
		}
		cid := classroomIDs[st.Classroom]
		if _, err := pool.Exec(ctx, `
			INSERT INTO students (school_id, classroom_id, nisn, name, password, gender)
			VALUES ($1, $2, $3, $4, 'password123', $5)
		`, schoolID, cid, st.NISN, st.Name, st.Gender); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

func seedQuestions(ctx context.Context, pool *pgxpool.Pool, schoolID int64, lessonIDs, classroomIDs map[string]int64) (int, error) {
	questions := []questionSeed{
		// Matematika (4)
		{
			Lesson: "Matematika", Classroom: "X IPA 1", Type: "pg", Difficulty: "mudah", Kompetensi: "KD 3.1 Persamaan Linear",
			Question: `<p>Diketahui persamaan $2x + 6 = 14$. Nilai $x$ yang memenuhi adalah...</p>`,
			Options:  [5]string{"2", "3", "4", "5", "6"},
			Answer:   []string{"3"},
		},
		{
			Lesson: "Matematika", Classroom: "X IPA 1", Type: "pg_kompleks", Difficulty: "sedang", Kompetensi: "KD 3.2 Bilangan Prima & Faktor",
			Question: `<p>Manakah dari bilangan berikut yang merupakan <strong>bilangan prima</strong>?</p>`,
			Options:  [5]string{"2", "9", "11", "15", "17"},
			Answer:   []string{"1", "3", "5"},
		},
		{
			Lesson: "Matematika", Classroom: "", Type: "isian", Difficulty: "mudah", Kompetensi: "KD 3.3 Geometri Datar",
			Question: `<p>Luas segitiga dengan panjang alas $10\text{ cm}$ dan tinggi $6\text{ cm}$ adalah ... $\text{cm}^2$.</p>`,
			Answer:   []string{"30"},
		},
		{
			Lesson: "Matematika", Classroom: "XI IPA 1", Type: "uraian", Difficulty: "sulit", Kompetensi: "KD 4.1 Persamaan Kuadrat",
			Question: `<p>Tentukan akar-akar persamaan kuadrat $x^2 - 5x + 6 = 0$ beserta langkah penyelesaiannya!</p>`,
			Answer:   []string{"Faktorkan menjadi (x - 2)(x - 3) = 0, sehingga akar-akarnya adalah x = 2 dan x = 3."},
		},

		// Informatika (5)
		{
			Lesson: "Informatika", Classroom: "", Type: "pg", Difficulty: "mudah", Kompetensi: "KD 3.1 Sistem Komputer",
			Question: `<p>Komponen perangkat keras yang berfungsi sebagai otak pemroses instruksi utama pada komputer adalah...</p>`,
			Options:  [5]string{"CPU (Processor)", "RAM", "Hard Disk", "Power Supply", "Monitor"},
			Answer:   []string{"1"},
		},
		{
			Lesson: "Informatika", Classroom: "", Type: "pg_kompleks", Difficulty: "sedang", Kompetensi: "KD 3.2 Perangkat Input/Output",
			Question: `<p>Pilih perangkat yang termasuk kategori <strong>perangkat masukan (input device)</strong>:</p>`,
			Options:  [5]string{"Keyboard", "Printer", "Mouse", "Scanner", "Speaker"},
			Answer:   []string{"1", "3", "4"},
		},
		{
			Lesson: "Informatika", Classroom: "", Type: "benar_salah", Difficulty: "mudah", Kompetensi: "KD 3.1 Memori Komputer",
			Question: `<p>RAM (Random Access Memory) bersifat <em>volatile</em>, artinya data yang tersimpan akan hilang ketika aliran listrik dimatikan.</p>`,
			Answer:   []string{"benar"},
		},
		{
			Lesson: "Informatika", Classroom: "", Type: "menjodohkan", Difficulty: "sedang", Kompetensi: "KD 3.3 Perangkat Lunak",
			Question: `<p>Pasangkan ekstensi berkas berikut dengan aplikasi utamanya!</p>`,
			Answer: []map[string]string{
				{"premis": ".docx", "respon": "Microsoft Word"},
				{"premis": ".xlsx", "respon": "Microsoft Excel"},
				{"premis": ".pptx", "respon": "Microsoft PowerPoint"},
			},
		},
		{
			Lesson: "Informatika", Classroom: "", Type: "isian", Difficulty: "mudah", Kompetensi: "KD 3.4 Jaringan Komputer",
			Question: `<p>Protokol standar yang digunakan untuk mengakses halaman web secara terenkripsi adalah...</p>`,
			Answer:   []string{"HTTPS"},
		},

		// Bahasa Indonesia (4)
		{
			Lesson: "Bahasa Indonesia", Classroom: "", Type: "pg", Difficulty: "mudah", Kompetensi: "KD 3.1 Ejaan Bahasa Indonesia",
			Question: `<p>Penulisan kata baku yang tepat sesuai KBBI adalah...</p>`,
			Options:  [5]string{"Apotik", "Praktek", "Analisis", "Resiko", "Aktifitas"},
			Answer:   []string{"3"},
		},
		{
			Lesson: "Bahasa Indonesia", Classroom: "", Type: "benar_salah", Difficulty: "mudah", Kompetensi: "KD 3.2 Teks Eksposisi",
			Question: `<p>Paragraf deduktif memiliki kalimat utama yang terletak di akhir paragraf.</p>`,
			Answer:   []string{"salah"},
		},
		{
			Lesson: "Bahasa Indonesia", Classroom: "XI IPS 1", Type: "pg", Difficulty: "sedang", Kompetensi: "KD 3.3 Majas",
			Question: `<p>"Angin malam berbisik lembut menyapa dedaunan." Kalimat tersebut menggunakan majas...</p>`,
			Options:  [5]string{"Hiperbola", "Personifikasi", "Metafora", "Litotes", "Ironi"},
			Answer:   []string{"2"},
		},
		{
			Lesson: "Bahasa Indonesia", Classroom: "", Type: "uraian", Difficulty: "sedang", Kompetensi: "KD 4.1 Ringkasan Teks",
			Question: `<p>Jelaskan perbedaan utama antara teks laporan hasil observasi dan teks deskripsi!</p>`,
			Answer:   []string{"Laporan hasil observasi bersifat objektif, faktual, dan membahas objek secara umum; teks deskripsi menggambarkan objek secara spesifik dan subjektif melibatkan kesan indrawi."},
		},

		// Bahasa Inggris (4)
		{
			Lesson: "Bahasa Inggris", Classroom: "", Type: "pg", Difficulty: "mudah", Kompetensi: "KD 3.1 Tenses",
			Question: `<p>She ____ to school by bicycle every morning.</p>`,
			Options:  [5]string{"go", "goes", "going", "gone", "went"},
			Answer:   []string{"2"},
		},
		{
			Lesson: "Bahasa Inggris", Classroom: "", Type: "pg_kompleks", Difficulty: "sedang", Kompetensi: "KD 3.2 Irregular Verbs",
			Question: `<p>Which of the following words are <strong>irregular verbs</strong>?</p>`,
			Options:  [5]string{"Write", "Walk", "Speak", "Play", "Take"},
			Answer:   []string{"1", "3", "5"},
		},
		{
			Lesson: "Bahasa Inggris", Classroom: "", Type: "menjodohkan", Difficulty: "mudah", Kompetensi: "KD 3.3 Vocabulary",
			Question: `<p>Match the English words with their Indonesian meanings!</p>`,
			Answer: []map[string]string{
				{"premis": "Library", "respon": "Perpustakaan"},
				{"premis": "Schedule", "respon": "Jadwal"},
				{"premis": "Assignment", "respon": "Tugas"},
			},
		},
		{
			Lesson: "Bahasa Inggris", Classroom: "", Type: "isian", Difficulty: "mudah", Kompetensi: "KD 3.4 Antonym",
			Question: `<p>The opposite (antonym) of the word <em>"expensive"</em> is ...</p>`,
			Answer:   []string{"cheap"},
		},

		// Ilmu Pengetahuan Alam (3)
		{
			Lesson: "Ilmu Pengetahuan Alam", Classroom: "X IPA 2", Type: "pg", Difficulty: "mudah", Kompetensi: "KD 3.1 Gaya & Gerak",
			Question: `<p>Satuan internasional (SI) untuk besaran gaya adalah...</p>`,
			Options:  [5]string{"Joule", "Watt", "Newton", "Pascal", "Ampere"},
			Answer:   []string{"3"},
		},
		{
			Lesson: "Ilmu Pengetahuan Alam", Classroom: "", Type: "benar_salah", Difficulty: "mudah", Kompetensi: "KD 3.2 Fotosintesis",
			Question: `<p>Tumbuhan hijau menghasilkan oksigen sebagai salah satu produk dari proses fotosintesis.</p>`,
			Answer:   []string{"benar"},
		},
		{
			Lesson: "Ilmu Pengetahuan Alam", Classroom: "XII IPA 1", Type: "menjodohkan", Difficulty: "sedang", Kompetensi: "KD 3.3 Unsur Kimia",
			Question: `<p>Pasangkan lambang unsur kimia berikut dengan nama unsurnya!</p>`,
			Answer: []map[string]string{
				{"premis": "H2O", "respon": "Air"},
				{"premis": "O2", "respon": "Oksigen"},
				{"premis": "NaCl", "respon": "Natrium Klorida"},
			},
		},
	}

	created := 0
	for _, q := range questions {
		lid := lessonIDs[q.Lesson]
		var exists bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM questions WHERE lesson_id = $1 AND question = $2)
		`, lid, q.Question).Scan(&exists); err != nil {
			return created, err
		}
		if exists {
			continue
		}

		var cid any = nil
		if q.Classroom != "" {
			if id, ok := classroomIDs[q.Classroom]; ok {
				cid = id
			}
		}

		ansBytes, err := json.Marshal(q.Answer)
		if err != nil {
			return created, err
		}

		opt := func(s string) any {
			if s == "" {
				return nil
			}
			return s
		}

		if _, err := pool.Exec(ctx, `
			INSERT INTO questions (
				school_id, lesson_id, classroom_id, type, difficulty, kompetensi, question,
				option_1, option_2, option_3, option_4, option_5, answer
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb)
		`,
			schoolID, lid, cid, q.Type, q.Difficulty, q.Kompetensi, q.Question,
			opt(q.Options[0]), opt(q.Options[1]), opt(q.Options[2]), opt(q.Options[3]), opt(q.Options[4]),
			string(ansBytes),
		); err != nil {
			return created, err
		}
		created++
	}

	return created, nil
}
