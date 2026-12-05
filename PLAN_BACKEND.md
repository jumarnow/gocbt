# Plan Fase Implementasi Backend — Aplikasi CBT Baru (Golang + React JS)

> **Referensi Domain & Database:** `../ujian-online`  
> **Referensi Tampilan & UX Frontend (target integrasi API):** `../yuma-cbt`  
> **Tujuan Utama:** Mengganti stack Laravel/PHP dengan **Golang** (single compiled binary, memory footprint ~15–40 MB RAM idle, concurrency tinggi via goroutines) dan **React JS** SPA agar jauh lebih hemat resource VPS namun mempertahankan seluruh fitur, skema database, dan kompatibilitas data dari `ujian-online`.

---

## 1. Rekomendasi Stack & Arsitektur Backend (Hemat Resource VPS)

| Komponen | Pilihan Rekomendasi | Alasan Hemat Resource |
|---|---|---|
| **Language** | Go 1.23+ | Binary statis tunggal (~20–30 MB), tanpa runtime PHP-FPM/Composer, GC ringan. |
| **HTTP Router** | `chi` (`go-chi/chi/v5`) atau `Fiber v2` / `Echo` | Zero/low-allocation routing, middleware ringan, support `net/http` standar (jika `chi`/`echo`). |
| **Database** | PostgreSQL (`jackc/pgx/v5` + `pgxpool` / `sqlx` / `sqlc`) | Driver native Go paling cepat & hemat memori (`pgxpool`), mendukung `JSONB`, batch `CopyFrom`/pipelining, dan MVCC tanpa table lock saat ratusan siswa sync bersamaan. |
| **Migrations** | `golang-migrate` atau `goose` | Migrasi SQL deterministik dan ringan. |
| **Auth & Session** | JWT (HttpOnly Cookie / Bearer) + Server-side Session Store | Hemat RAM; untuk `students.session_id` (single-device lock) cukup cek token/session ID di cache in-memory / DB. |
| **Cache & Live State** | In-Memory Cache (`sync.Map` / TTL cache) + **Redis opsional** | Pada VPS kecil (512MB–1GB RAM), cache in-memory menghemat RAM ~50–100MB karena tidak wajib menjalankan Redis daemon, dengan interface `CacheStore` yang mudah di-switch ke Redis untuk multi-instance. |
| **Excel Import/Export** | `excelize/v2` (`github.com/xuri/excelize/v2`) | Streaming reader/writer hemat memori untuk ratusan/ribuan baris siswa & soal serta `GradesExport`. |
| **Word `.docx` Import** | Go `archive/zip` + `encoding/xml` (stdlib) | Parsing XML `.docx` + konversi OMML-to-LaTeX + ekstraksi gambar internal tanpa external binary/LibreOffice. |
| **QR Code** | `go-qrcode` (`github.com/skip2/go-qrcode`) | Generate PNG/SVG QR Code kartu peserta langsung di memory. |
| **Static & Media** | Serve `/storage/questions/*`, `/storage/settings/*`, + React `dist/` | Bisa di-serve langsung oleh Go (`http.FileServer`) atau di balik Nginx/Caddy reverse proxy. |

---

## 2. Arsitektur Folder Backend (`backend/`)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go                  # Entrypoint, wiring DI, graceful shutdown
├── internal/
│   ├── config/                      # Env loader (DB, JWT, APP_EXPIRED_AT, APP_MAX_STUDENTS, storage path)
│   ├── database/
│   │   ├── postgres.go              # pgxpool (MaxConns, MinConns hemat VPS)
│   │   └── migrations/              # SQL migrations PostgreSQL (mapping skema ujian-online)
│   ├── cache/                       # CacheStore interface (Memory TTL + Redis opsional)
│   ├── middleware/
│   │   ├── auth_user.go             # JWT/Session Admin & Guru
│   │   ├── auth_student.go          # JWT + validasi single-session (students.session_id)
│   │   ├── role.go                  # RBAC: admin, guru (+ RestrictsTeacherLessons)
│   │   ├── subscription.go          # Guard APP_EXPIRED_AT (blokir mutasi saat expired)
│   │   └── cors_security.go         # CORS, rate-limit ringan, request ID, recovery
│   ├── domain/                      # Struct entity & DTO
│   ├── repository/                  # Query SQL teroptimasi (sqlx/database/sql)
│   ├── service/
│   │   ├── auth_service.go
│   │   ├── grading_service.go       # AnswerEvaluator (6 tipe soal) & weighted GradingService
│   │   ├── exam_runner_service.go   # Start exam, randomization, bulk upsert answers, finalize
│   │   ├── import_excel_service.go  # Students & QuestionBank Excel parser + template generator
│   │   ├── import_word_service.go   # DOCX XML table parser + OMML-to-LaTeX + inline image extractor
│   │   ├── export_excel_service.go  # GradesExport (.xlsx) dengan styling
│   │   ├── print_card_service.go    # Config kartu ujian + QR code generator
│   │   ├── monitoring_service.go    # Live monitoring sesi ujian (heartbeat + DB state)
│   │   └── storage_service.go       # Validasi magic bytes gambar (JPG/PNG/GIF/WebP <= 5MB) & cleanup
│   └── handler/
│       ├── auth_handler.go
│       ├── admin/                   # Dashboard, Lessons, Classrooms, Students, Users, Questions, Exams, Sessions, Reports, PrintCards, Settings
│       ├── teacher/                 # Scoped by lesson_user
│       └── student/                 # Dashboard, Confirmation, ExamWorkspace Hydration, Sync, Leave/Anti-Cheat, End, Result
└── storage/
    ├── questions/                   # Gambar soal & opsi
    └── settings/                    # Logo sekolah, secondary logo, tanda tangan kartu
```

---

## 3. Skema Database Inti PostgreSQL (Mengacu Penuh pada `ujian-online`)

Seluruh tabel dan relasi dari `../ujian-online` dipetakan ke PostgreSQL dengan penyesuaian tipe data idiomatik (`BIGSERIAL` / `GENERATED ALWAYS AS IDENTITY`, `JSONB`, `TEXT`, `TIMESTAMPTZ`, `BOOLEAN`, serta `VARCHAR` + `CHECK` constraint sebagai pengganti `ENUM` MySQL agar fleksibel saat migrasi):

1. **`users`**: `id` (`BIGSERIAL` PK), `name`, `email` (`VARCHAR` unique), `role` (`VARCHAR` default `'guru'`, check `admin`/`guru`), `password` (bcrypt), `two_factor_secret` (`TEXT`), `two_factor_recovery_codes` (`TEXT`), `two_factor_confirmed_at` (`TIMESTAMPTZ`), `created_at`, `updated_at`.
2. **`lessons`**: `id`, `title` (`VARCHAR` unique), `created_at`, `updated_at`.
3. **`lesson_user`**: `id`, `lesson_id` (FK `ON DELETE CASCADE`), `user_id` (FK `ON DELETE CASCADE`), unique `(lesson_id, user_id)`. *(Membatasi akses Guru hanya ke mapel yang ditugaskan).*
4. **`classrooms`**: `id`, `title` (`VARCHAR` unique), `created_at`, `updated_at`.
5. **`students`**: `id`, `classroom_id` (FK `ON DELETE CASCADE`), `nisn` (`VARCHAR` unique), `name`, `password` *(disimpan/mendukung plaintext seperti `ujian-online` karena dicetak di kartu ujian, atau opsi enkripsi reversibel jika diinginkan)*, `gender` (`CHAR(1)` check `L`/`P`), `session_id` (`VARCHAR` nullable untuk single-device lock), `created_at`, `updated_at`.
6. **`questions`**: `id`, `lesson_id` (FK `ON DELETE SET NULL`), `classroom_id` (FK `ON DELETE SET NULL` — `NULL` berarti Umum/Semua Kelas), `type` (`VARCHAR` check `pg`/`pg_kompleks`/`benar_salah`/`menjodohkan`/`isian`/`uraian`), `difficulty` (`VARCHAR` nullable check `mudah`/`sedang`/`sulit`), `kompetensi` (`VARCHAR` nullable), `question` (`TEXT` HTML + LaTeX), `image`, `option_1..5` (`TEXT`), `option_1_image..option_5_image`, `answer` (`JSONB`), `created_at`, `updated_at`.
7. **`exams`**: `id`, `title`, `lesson_id` (FK `ON DELETE CASCADE`), `duration` (`INTEGER` menit), `description` (`TEXT`), `random_question` (`CHAR(1)` `'Y'|'N'`), `random_answer` (`CHAR(1)` `'Y'|'N'`), `show_answer` (`CHAR(1)` `'Y'|'N'`), `question_weights` (`JSONB` bobot per tipe soal), `created_at`, `updated_at`.
8. **`classroom_exam`**: `id`, `classroom_id` (FK `ON DELETE CASCADE`), `exam_id` (FK `ON DELETE CASCADE`), `created_at`, `updated_at`. *(Relasi many-to-many ujian ke banyak kelas).*
9. **`exam_questions`**: `id`, `exam_id` (FK `ON DELETE CASCADE`), `question_id` (FK `ON DELETE CASCADE`), `order_number` (`INTEGER` nullable), `created_at`, `updated_at`.
10. **`exam_sessions`**: `id`, `exam_id` (FK `ON DELETE CASCADE`), `title`, `token` (`VARCHAR(6)`), `token_last_refreshed_at` (`TIMESTAMPTZ`), `start_time` (`TIMESTAMPTZ`), `end_time` (`TIMESTAMPTZ`), `created_at`, `updated_at`.
11. **`exam_groups`**: `id`, `exam_id` (FK `ON DELETE CASCADE`), `exam_session_id` (FK `ON DELETE CASCADE`), `student_id` (FK `ON DELETE CASCADE`), `created_at`, `updated_at`. *(Peserta yang di-enroll ke sesi).*
12. **`answers`**: `id`, `exam_id` (FK), `exam_session_id` (FK), `question_id` (FK), `student_id` (FK), `question_order` (`INTEGER`), `answer_order` (`VARCHAR` csv mis. `"1,3,4,2"`), `answer` (`TEXT`), `is_correct` (`CHAR(1)` `'Y'|'N'`), `manual_score` (`NUMERIC(5,2)` nullable), `is_graded` (`CHAR(1)` `'Y'|'N'`), `created_at`, `updated_at`. *(Index komposit `(exam_id, student_id, exam_session_id)`).*
13. **`grades`**: `id`, `exam_id` (FK), `exam_session_id` (FK), `student_id` (FK), `duration` (`BIGINT`/`INTEGER` **dalam milidetik**), `start_time` (`TIMESTAMPTZ`), `end_time` (`TIMESTAMPTZ`), `total_correct` (`INTEGER`), `grade` (`NUMERIC(5,2)`), `leave_count` (`INTEGER` default 0), `is_blocked` (`BOOLEAN` default `false`), `created_at`, `updated_at`. *(Index komposit `(exam_id, student_id)` & `(exam_id, student_id, exam_session_id)`).*
14. **`settings`**: `id`, `app_name`, `app_logo`, `enable_min_time_submit` (`BOOLEAN`), `min_time_submit` (`INTEGER`), `enable_auto_block` (`BOOLEAN`), `enable_auto_refresh_token` (`BOOLEAN`), `auto_refresh_token_time` (`INTEGER`), `exam_card_settings` (`JSONB`), `created_at`, `updated_at`.

> **Catatan Migrasi Data Lama (`ujian-online`):** Jika perlu mengimpor data dari MySQL (`db_ujian_online_*.sql`), siapkan script/CLI migrasi satu kali (atau `pgloader`) untuk menyalin data beserta reset sequence `setval(pg_get_serial_sequence(...))` dan normalisasi `questions.answer` yang sempat double-encoded JSON menjadi `JSONB` valid.

---

## 4. Fase Implementasi Backend

### Fase 1: Foundation, Database, & Core Infrastructure
**Target:** Project Go siap jalan, koneksi PostgreSQL efisien, migrasi schema identik `ujian-online`, konfigurasi & cache layer aktif.
- [ ] Init Go module (`go.mod`), struktur folder `cmd/` & `internal/`, serta config loader (`.env`: `DATABASE_URL` / `DB_*`, `JWT_SECRET`, `APP_TIMEZONE=Asia/Jakarta`, `APP_EXPIRED_AT`, `APP_MAX_STUDENTS`, `STORAGE_PATH`).
- [ ] Setup PostgreSQL `pgxpool` yang hemat koneksi & RAM untuk VPS (`MaxConns=20`, `MinConns=2`, `MaxConnLifetime=30m`, `MaxConnIdleTime=5m`).
- [ ] Buat file migrasi SQL PostgreSQL (`001` s/d `014`) yang mencerminkan skema final `ujian-online` beserta seluruh foreign key, `CHECK` constraints, `JSONB`, dan composite performance indexes (`answers_exam_student_session_index`, `grades_exam_student_index`, `grades_exam_student_session_index`).
- [ ] Buat seeder awal (Admin default `admin@admin.com`, `settings` default, dan opsi data dummy).
- [ ] Implementasi `CacheStore` in-memory dengan TTL (`app_setting` TTL 3600s, `students_total_count` TTL 300s) + wrapper response JSON standar (`{ success, message, data, meta, errors }`).
- [ ] Implementasi endpoint `/api/health` dan `/api/public/settings` (mengembalikan `app_name`, `app_logo` untuk halaman login React ala `yuma-cbt`).

### Fase 2: Autentikasi, RBAC, Single-Session Lock, & License Guard
**Target:** Sistem login aman untuk Admin, Guru, dan Siswa dengan aturan persis seperti `ujian-online`.
- [ ] **Auth Staff (`users`)**:
  - `POST /api/auth/login` (email + password bcrypt), `POST /api/auth/logout`, `GET /api/auth/me`.
  - Support 2FA TOTP (opsional sesuai kolom `two_factor_*` pada tabel `users`).
  - `GET/PUT /api/profile` (update nama, email, password).
- [ ] **Auth Siswa (`students`) — Single Session Lock**:
  - `POST /api/student/login` (`nisn` + `password`).
  - Generate `session_id` unik baru setiap login sukses, simpan ke `students.session_id` dan embed di JWT/cookie.
  - Middleware `AuthStudent`: membandingkan `session_id` di token/cookie dengan `students.session_id` di DB (atau cache). Jika berbeda, kembalikan `401` (`"Akun Anda telah login di perangkat lain"`) sehingga perangkat lama otomatis logout.
  - `POST /api/student/logout`: set `students.session_id = NULL`.
- [ ] **Middleware RBAC & Teacher Scope**:
  - Role middleware (`admin`, `guru`).
  - Helper `RestrictsTeacherLessons`: mengambil daftar `lesson_id` dari `lesson_user` untuk memfilter seluruh endpoint `/api/guru/*`.
- [ ] **Middleware Subscription & Quota (`SubscriptionHelper`)**:
  - Blokir seluruh request mutasi (`POST/PUT/PATCH/DELETE`) dengan `403` jika `now() > APP_EXPIRED_AT`, dan endpoint `GET /api/license` untuk status kuota siswa (`current_students`, `max_students`, `days_remaining`).

### Fase 3: Master Data & Manajemen Pengguna (Admin & Guru)
**Target:** Seluruh CRUD master data + validasi + pembatasan akses guru + import/export Excel siswa.
- [ ] **Lessons (`/api/admin/lessons`, `/api/guru/lessons`)**: CRUD + pagination (`q`, `per_page`: 20/25/50/100). Guru hanya `GET` mapel miliknya.
- [ ] **Classrooms (`/api/admin/classrooms`)**: CRUD + pencarian + validasi unique `title`.
- [ ] **Teachers/Users (`/api/admin/users`)**: CRUD user `role = 'guru'` beserta sync `lesson_ids` ke `lesson_user`.
- [ ] **Students (`/api/admin/students`)**:
  - CRUD siswa dengan pengecekan `APP_MAX_STUDENTS` (`SubscriptionHelper::isStudentLimitReached`).
  - `GET /api/admin/students/export-format`: generate template `.xlsx` (`nisn, name, password, gender, classroom`).
  - `POST /api/admin/students/import`: parsing Excel dengan `excelize`, normalisasi NISN string (mencegah scientific notation float Excel), normalisasi gender `L/P`, lookup `classroom` by title, skip jika kuota penuh, return ringkasan `imported`, `skipped_limit`, dan daftar error per baris.

### Fase 4: Bank Soal, Inline Image, & Import Excel / Word (OMML-to-LaTeX)
**Target:** Modul bank soal lengkap dengan 6 tipe soal dan parser import paling kompleks dari `ujian-online`.
- [ ] **Storage & Inline Image Service**:
  - `POST /api/editor/upload-image` (Admin/Guru): validasi magic bytes & ekstensi (`jpg/jpeg/png/gif/webp`, max 5 MB), simpan ke `storage/questions/`, return `{ url: "/storage/questions/..." }`.
  - Proses HTML soal (`processHtmlOrFail`): ekstrak `data:image/...;base64,...` di HTML editor menjadi file fisik di `storage/questions/` agar DB tidak bengkak oleh base64.
  - Cleanup file gambar soal & `option_1_image..option_5_image` saat update/delete/bulk-destroy.
- [ ] **CRUD Question Bank (`/api/admin/questions`, `/api/guru/questions`)**:
  - Mendukung 6 tipe: `pg`, `pg_kompleks`, `benar_salah`, `menjodohkan`, `isian`, `uraian`.
  - Filter: `q` (search teks soal), `lesson_id`, `classroom_id` (termasuk filter `"general"` untuk `classroom_id IS NULL`), `type`, `difficulty`, serta pagination.
  - `DELETE /api/admin/questions/bulk-destroy` (+ versi `/api/guru/...`).
- [ ] **Import & Export Format Excel Soal**:
  - `GET /api/.../questions/export-format`: generate `.xlsx` (baris 1 header, baris 2 instruksi, baris 3 kosong, baris 4+ contoh).
  - `POST /api/.../questions/import`: parser jawaban per tipe (`QuestionAnswerImportParser` — dukung `1-5`, `1,3,5`, `Benar/Salah`, pasangan `Premis = Respon | ...`, teks isian/uraian), resolver `lesson` & `classroom` (by nama atau ID), mapping difficulty `easy/medium/hard` -> `mudah/sedang/sulit`.
- [ ] **Import & Export Format Word (`.docx`) Soal**:
  - `GET /api/.../questions/export-format-word`: download template `.docx` statis.
  - `POST /api/.../questions/import-word`:
    - Buka `.docx` sebagai ZIP (`archive/zip`), baca `word/document.xml` & `word/_rels/document.xml.rels`.
    - Konversi elemen matematika Word `<m:oMath>` / `<m:oMathPara>` menjadi string LaTeX (`$...$` / `$$...$$`) agar dirender KaTeX di React.
    - Ekstrak gambar embedded di dalam sel tabel (kolom `question` dan `option_1..5`) dan simpan ke `storage/questions/`.
    - Parse baris tabel dengan validasi kolom wajib (`lesson`/`lesson_id`, `type`, `question`) dan scoping `allowedLessonIds` untuk Guru.

### Fase 5: Manajemen Ujian, Sesi Ujian, Token Auto-Refresh, & Enrollment
**Target:** Konfigurasi paket ujian, bobot nilai, penjadwalan sesi, token dinamis, dan pendaftaran peserta.
- [ ] **Exams (`/api/admin/exams`, `/api/guru/exams`)**:
  - CRUD ujian + sync pivot `classroom_exam` (`classroom_ids`).
  - Simpan `question_weights` JSON (`pg`, `pg_kompleks`, `benar_salah`, `menjodohkan`, `isian`, `uraian`).
  - `GET /api/.../exams/:id`: detail ujian + soal terpasang (paginated) + daftar `availableQuestions` (mapel sama, belum terpasang).
  - `POST /api/.../exams/:id/assign-questions-random`: acak sejumlah `question_count` dari bank soal dengan filter `classroom_id` & `include_general`.
  - `POST /api/.../exams/:id/assign-questions-manual`: pasang daftar `question_ids`.
  - `DELETE /api/.../exams/:id/questions/:question_id`: lepas soal dari ujian.
- [ ] **Exam Sessions (`/api/admin/exam-sessions`, `/api/guru/exam-sessions`)**:
  - CRUD sesi (`title`, `exam_id`, `start_time`, `end_time`), otomatis generate `token` 6 karakter uppercase alfanumerik.
  - Implementasi **Lazy Token Auto-Refresh (`refreshSessionTokenIfNeeded`)**: saat list/detail sesi diakses atau saat siswa verifikasi token, cek `settings.enable_auto_refresh_token` dan selisih menit sejak `token_last_refreshed_at ?? updated_at` >= `auto_refresh_token_time`. Jika lewat, generate token baru secara atomic di DB.
  - Endpoint `POST /api/.../exam-sessions/:id/refresh-token` (manual refresh opsional di UI).
- [ ] **Enrollment (`exam_groups`)**:
  - `GET /api/.../exam-sessions/:id/enroll`: daftar siswa di kelas peserta ujian yang belum di-enroll.
  - `POST /api/.../exam-sessions/:id/enroll`: bulk insert `student_ids` ke `exam_groups`.
  - `DELETE /api/.../exam-sessions/:id/enroll/:exam_group_id`: hapus peserta dari sesi.

### Fase 6: Engine Ujian Siswa (One-Time Hydration, Offline Sync, Anti-Cheat, & Grading)
**Target:** Endpoint ber-concurrency tinggi & hemat query saat ratusan/ribuan siswa ujian bersamaan, kompatibel dengan UI `yuma-cbt` (ExamWorkspace, StickyTimer, SyncIndicator, CheatWarningModal).
- [ ] **Grading & AnswerEvaluator Engine (`internal/service/grading_service.go`)**:
  - `AnswerEvaluator`: evaluasi otomatis 5 tipe (`pg`, `pg_kompleks`, `benar_salah`, `menjodohkan`, `isian`) termasuk normalisasi nested JSON string (handling legacy double-encoded JSON di `ujian-online`), case-insensitive `isian`, sorting himpunan `pg_kompleks`, dan sorting pasangan `{premis, respon}` pada `menjodohkan`.
  - `GradingService`: kalkulasi skor berbobot (`avg_score` per tipe × `weight / 100`), breakdown per tipe soal, serta penghormatan `manual_score` & `is_graded` untuk `isian`/`uraian`.
- [ ] **Student Dashboard & Confirmation**:
  - `GET /api/student/dashboard`: daftar `exam_groups` siswa beserta status waktu sesi, status `grades` (lazy create row `grades` default `duration = exam.duration * 60000` jika belum ada), hitung `manual_total_count` & `manual_pending_count`, sembunyikan `grade` & `total_correct` jika `show_answer == 'N'`.
  - `GET /api/student/exams/:exam_group_id/confirmation`: detail ujian, sesi, status blokir/selesai, dan aturan `min_time_submit`.
- [ ] **Start Exam & One-Time Hydration**:
  - `POST /api/student/exams/:exam_group_id/start`:
    - Trigger `refreshSessionTokenIfNeeded()`; jika token baru saja ter-refresh, kembalikan error agar siswa minta token terbaru ke pengawas.
    - Validasi token input, rentang waktu sesi (`start_time <= now <= end_time`), status `is_blocked`, dan apakah `end_time` sudah terisi.
    - Jika `grades.start_time == NULL`: set `start_time = now()`, ambil soal ujian (acak jika `random_question = 'Y'`), acak opsi jawaban (`answer_order`, jika `random_answer = 'Y'`), lalu **1x Bulk INSERT** ke `answers`.
  - `GET /api/student/exams/:exam_group_id/workspace` *(adopsi efisiensi `yuma-cbt`)*:
    - Mengembalikan **payload terhidrasi 1 kali** (info ujian, server timestamp & `remaining_ms` dari `grades.duration`, seluruh soal + opsi sesuai `answer_order` **tanpa kunci jawaban `questions.answer`** kecuali untuk mode tertentu, serta `answers` tersimpan) agar perpindahan nomor soal di React 100% instan tanpa request DB berulang! *(Tetap dukung pagination/per-nomor jika diperlukan).*
- [ ] **Timer Sync, Batch Draft Sync, & Anti-Cheat**:
  - `GET /api/student/exams/:exam_group_id/time`: sinkronisasi sisa waktu dengan server.
  - `POST /api/student/exams/sync`: transaksi DB (`pgx.Tx`) dengan `SELECT ... FOR UPDATE` pada `grades`, update `duration` (ms), dan **batch update `answers` via `UPDATE answers AS a SET ... FROM (VALUES ...) AS v(...) WHERE a.id = v.id`** (atau `UNNEST`) untuk dirty draft answers dari `localStorage` queue React.
  - `POST /api/student/exams/answer`: simpan jawaban tunggal (alternatif non-batch).
  - `POST /api/student/exams/:exam_group_id/leave`: transaksi `FOR UPDATE` pada `grades`, flush draft answers terakhir yang belum tersinkron, increment `leave_count`, dan set `is_blocked = 1` jika `settings.enable_auto_block == true`.
- [ ] **End Exam & Result**:
  - `POST /api/student/exams/end`: validasi `enable_min_time_submit` / `min_time_submit` (jika aktif dan belum lewat waktu minimal), transaksi `FOR UPDATE` pada `grades`, flush final answers, jalankan `GradingService::calculateGradeSummary`, simpan `end_time`, `total_correct`, `grade`.
  - `GET /api/student/exams/:exam_group_id/result`: tampilkan hasil & `typeBreakdown` jika `show_answer == 'Y'`, atau status menunggu koreksi untuk soal `isian`/`uraian`.

### Fase 7: Laporan Nilai, Koreksi Manual, Live Monitoring, Cetak Kartu, & Pengaturan
**Target:** Melengkapi seluruh fitur backoffice dari `ujian-online` + fitur `Live Monitoring` dari UI `yuma-cbt`.
- [ ] **Reports & Manual Grading (`/api/admin/reports`, `/api/guru/reports`)**:
  - `GET /api/.../reports`: daftar ujian + filter (`lesson`, `classroom`, `status`: `berlangsung`/`selesai`) + jumlah peserta.
  - `GET /api/.../reports/:exam_id`: statistik (`total`, `avg`, `highest`, `lowest`), filter `classroom_id`, list nilai siswa (matching sesi tempat siswa punya jawaban), dan `pendingPerStudent` untuk soal `isian`/`uraian`.
  - `GET /api/.../reports/:exam_id/analyze/:student_id`: detail jawaban per nomor + sync otomatis nilai PG/kompleks/BS/menjodohkan/isian + bobot soal.
  - `POST /api/.../reports/:exam_id/grade-answer`: simpan `manual_score` (0–100), set `is_graded = 'Y'`, `is_correct = (score >= 50 ? 'Y' : 'N')`, auto recalculate `grades`.
  - `POST /api/.../reports/:exam_id/recalculate/:student_id`: hitung ulang seluruh nilai siswa.
  - `POST /api/.../reports/unblock/:grade_id`: reset `is_blocked = 0` & `leave_count = 0`.
  - `POST /api/.../reports/finalize/:grade_id`: paksa selesai ujian siswa berdasarkan jawaban terakhir di DB (`GradingService::finalizeGrade`).
  - `GET /api/.../reports/export`: download `.xlsx` (`GradesExport` dengan format & styling persis `ujian-online`).
- [ ] **Live Monitoring Real-time (Kolaborasi Fitur `ujian-online` + UI `yuma-cbt`)**:
  - `GET /api/.../monitoring/:session_id`: list peserta ter-enroll di sesi tersebut, status (`belum_mulai` / `online` / `offline` / `diblokir` / `selesai` berbasis heartbeat/last-sync timestamp di cache), sisa waktu aktual, progress soal terjawab, dan `leave_count` (pelanggaran).
  - Quick actions: Unblock, Force Finalize, dan Reset Session (`students.session_id = NULL` jika siswa ganti perangkat).
- [ ] **Cetak Kartu Peserta (`/api/admin/print-cards`, `/api/guru/print-cards`)**:
  - `GET /api/.../print-cards/classrooms` & `GET /api/.../print-cards/:classroom_id/students`.
  - `GET /api/.../print-cards/config`: ambil `exam_card_settings` (fallback default themes `classic/modern/official/compact`, presets `id_card/medium/large/custom`, paper size `A4/F4/Letter/Legal`, font families).
  - `POST /api/admin/print-cards/template` & `DELETE /api/admin/print-cards/template`: simpan/reset konfigurasi JSON + upload `secondary_logo` & `signature_image` ke `storage/settings/`.
  - `POST /api/.../print-cards/data`: kembalikan data kartu siap render/print di React (atau PDF/HTML print view) lengkap dengan QR code SVG/Base64 (`nisn` atau JSON `login_info`).
- [ ] **Settings & Reset Data (`/api/admin/settings`)**:
  - `GET /api/admin/settings` & `PUT /api/admin/settings` (multipart untuk `app_logo`, `app_name`, `enable_min_time_submit`, `min_time_submit`, `enable_auto_block`, `enable_auto_refresh_token`, `auto_refresh_token_time`).
  - `POST /api/admin/settings/reset-data`: validasi PIN (konfigurasi env `RESET_DATA_PIN`, default `12345678`), jalankan `TRUNCATE TABLE grades, answers, exam_groups, exam_sessions, exam_questions, exams, questions, students, classrooms, lessons RESTART IDENTITY CASCADE` dan `DELETE FROM users WHERE role = 'guru'` dalam transaksi PostgreSQL, lalu bersihkan cache.

### Fase 8: Pengujian, Optimasi Memori/Concurrency, & Deployment VPS
**Target:** Memastikan backend stabil untuk ratusan/ribuan peserta bersamaan pada VPS hemat resource (mis. 1–2 vCPU, 1–2 GB RAM).
- [ ] **Unit & Integration Tests**:
  - Test `AnswerEvaluator` (semua 6 tipe soal termasuk legacy double-encoded JSON & edge cases).
  - Test `GradingService` (bobot campuran, manual score, pending count).
  - Test `OmmlToLatexConverter` & `WordQuestionImportService` (sample `.docx` ber-rumus & gambar).
  - Test race condition `syncDraftAnswers`, `leaveExam`, dan `endExam`.
- [ ] **Load Testing & Profiling (`pprof` + `k6`/`vegeta`)**:
  - Simulasi 500–1000 siswa concurrent melakukan `start`, `sync`, dan `endExam`; verifikasi penggunaan RAM Go & PostgreSQL tetap rendah dan tidak ada lock contention / deadlock.
- [ ] **Packaging & Deployment**:
  - Multi-stage `Dockerfile` (builder `golang:1.23-alpine` -> final image `alpine` atau `distroless` < 30 MB).
  - Contoh konfigurasi `systemd` service + `Caddyfile` / `nginx.conf` (Gzip/Brotli, cache header untuk `/storage/*`, proxy `/api/*` ke Go binary).

---

## 5. Checklist Verifikasi Kesiapan Integrasi Frontend (`yuma-cbt` Style in React)

Sebelum masuk ke fase implementasi Frontend React JS, pastikan backend menyediakan:
1. Kontrak JSON konsisten (`snake_case`) dan OpenAPI/Swagger atau dokumentasi endpoint per modul.
2. Endpoint khusus yang dibutuhkan pola UI `yuma-cbt`:
   - `GET /api/student/exams/:exam_group_id/workspace` (One-time hydration agar navigasi grid soal & offline `localStorage` instan).
   - `POST /api/student/exams/sync` (Debounced batch sync + support `navigator.sendBeacon` / `fetch(..., { keepalive: true })` saat `pagehide`).
   - `GET /api/.../monitoring/:session_id` (Live monitoring peserta, online/offline status, pelanggaran, dan kontrol cepat).
3. Header CORS & Cookie/Token yang rapi untuk development (`Vite` dev server) maupun production (single-origin di balik Nginx/Go static server).
