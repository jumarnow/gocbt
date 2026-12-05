-- 001_init_schema.sql
-- Skema PostgreSQL lengkap mengacu pada database ujian-online

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    role VARCHAR(50) NOT NULL DEFAULT 'guru' CHECK (role IN ('admin', 'guru')),
    email_verified_at TIMESTAMPTZ NULL,
    password VARCHAR(255) NOT NULL,
    two_factor_secret TEXT NULL,
    two_factor_recovery_codes TEXT NULL,
    two_factor_confirmed_at TIMESTAMPTZ NULL,
    remember_token VARCHAR(100) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lessons (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lesson_user (
    id BIGSERIAL PRIMARY KEY,
    lesson_id BIGINT NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (lesson_id, user_id)
);
CREATE INDEX IF NOT EXISTS lesson_user_user_id_idx ON lesson_user(user_id);

CREATE TABLE IF NOT EXISTS classrooms (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS students (
    id BIGSERIAL PRIMARY KEY,
    classroom_id BIGINT NOT NULL REFERENCES classrooms(id) ON DELETE CASCADE,
    nisn VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    gender CHAR(1) NOT NULL DEFAULT 'L' CHECK (gender IN ('L', 'P')),
    session_id VARCHAR(255) NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS students_classroom_id_idx ON students(classroom_id);

CREATE TABLE IF NOT EXISTS questions (
    id BIGSERIAL PRIMARY KEY,
    lesson_id BIGINT NULL REFERENCES lessons(id) ON DELETE SET NULL,
    classroom_id BIGINT NULL REFERENCES classrooms(id) ON DELETE SET NULL,
    type VARCHAR(30) NOT NULL DEFAULT 'pg' CHECK (type IN ('pg', 'pg_kompleks', 'benar_salah', 'menjodohkan', 'isian', 'uraian')),
    difficulty VARCHAR(20) NULL CHECK (difficulty IN ('mudah', 'sedang', 'sulit')),
    kompetensi VARCHAR(255) NULL,
    question TEXT NOT NULL,
    image VARCHAR(255) NULL,
    option_1 TEXT NULL,
    option_1_image VARCHAR(255) NULL,
    option_2 TEXT NULL,
    option_2_image VARCHAR(255) NULL,
    option_3 TEXT NULL,
    option_3_image VARCHAR(255) NULL,
    option_4 TEXT NULL,
    option_4_image VARCHAR(255) NULL,
    option_5 TEXT NULL,
    option_5_image VARCHAR(255) NULL,
    answer JSONB NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS questions_lesson_id_idx ON questions(lesson_id);
CREATE INDEX IF NOT EXISTS questions_classroom_id_idx ON questions(classroom_id);

CREATE TABLE IF NOT EXISTS exams (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    lesson_id BIGINT NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    duration INTEGER NOT NULL,
    description TEXT NOT NULL,
    random_question CHAR(1) NOT NULL DEFAULT 'Y' CHECK (random_question IN ('Y', 'N')),
    random_answer CHAR(1) NOT NULL DEFAULT 'Y' CHECK (random_answer IN ('Y', 'N')),
    show_answer CHAR(1) NOT NULL DEFAULT 'N' CHECK (show_answer IN ('Y', 'N')),
    question_weights JSONB NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS exams_lesson_id_idx ON exams(lesson_id);

CREATE TABLE IF NOT EXISTS classroom_exam (
    id BIGSERIAL PRIMARY KEY,
    classroom_id BIGINT NOT NULL REFERENCES classrooms(id) ON DELETE CASCADE,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (classroom_id, exam_id)
);

CREATE TABLE IF NOT EXISTS exam_questions (
    id BIGSERIAL PRIMARY KEY,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    question_id BIGINT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    order_number INTEGER NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (exam_id, question_id)
);

CREATE TABLE IF NOT EXISTS exam_sessions (
    id BIGSERIAL PRIMARY KEY,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    token VARCHAR(6) NULL,
    token_last_refreshed_at TIMESTAMPTZ NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS exam_sessions_exam_id_idx ON exam_sessions(exam_id);

CREATE TABLE IF NOT EXISTS exam_groups (
    id BIGSERIAL PRIMARY KEY,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    exam_session_id BIGINT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS exam_groups_session_idx ON exam_groups(exam_session_id);
CREATE INDEX IF NOT EXISTS exam_groups_student_idx ON exam_groups(student_id);

CREATE TABLE IF NOT EXISTS answers (
    id BIGSERIAL PRIMARY KEY,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    exam_session_id BIGINT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    question_id BIGINT NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    question_order INTEGER NOT NULL,
    answer_order VARCHAR(255) NOT NULL,
    answer TEXT NULL,
    is_correct CHAR(1) NOT NULL DEFAULT 'N' CHECK (is_correct IN ('Y', 'N')),
    manual_score NUMERIC(5,2) NULL,
    is_graded CHAR(1) NOT NULL DEFAULT 'N' CHECK (is_graded IN ('Y', 'N')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS answers_exam_student_session_index ON answers(exam_id, student_id, exam_session_id);

CREATE TABLE IF NOT EXISTS grades (
    id BIGSERIAL PRIMARY KEY,
    exam_id BIGINT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    exam_session_id BIGINT NOT NULL REFERENCES exam_sessions(id) ON DELETE CASCADE,
    student_id BIGINT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    duration INTEGER NOT NULL,
    start_time TIMESTAMPTZ NULL,
    end_time TIMESTAMPTZ NULL,
    total_correct INTEGER NOT NULL DEFAULT 0,
    grade NUMERIC(5,2) NOT NULL DEFAULT 0,
    leave_count INTEGER NOT NULL DEFAULT 0,
    is_blocked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS grades_exam_student_index ON grades(exam_id, student_id);
CREATE INDEX IF NOT EXISTS grades_exam_student_session_index ON grades(exam_id, student_id, exam_session_id);

CREATE TABLE IF NOT EXISTS settings (
    id BIGSERIAL PRIMARY KEY,
    app_name VARCHAR(255) NOT NULL DEFAULT 'YUME CBT',
    app_logo VARCHAR(255) NULL,
    enable_min_time_submit BOOLEAN NOT NULL DEFAULT FALSE,
    min_time_submit INTEGER NOT NULL DEFAULT 0,
    enable_auto_block BOOLEAN NOT NULL DEFAULT FALSE,
    enable_auto_refresh_token BOOLEAN NOT NULL DEFAULT FALSE,
    auto_refresh_token_time INTEGER NOT NULL DEFAULT 15,
    exam_card_settings JSONB NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
