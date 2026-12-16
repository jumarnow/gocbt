-- 002_multi_school.sql
-- Multi-school tenancy support: schools table, superadmin role, and school_id scoping

CREATE TABLE IF NOT EXISTS schools (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) NULL UNIQUE,
    address TEXT NULL,
    phone VARCHAR(50) NULL,
    email VARCHAR(255) NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    max_students INTEGER NULL CHECK (max_students IS NULL OR max_students > 0),
    expired_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed a default school only when migrating an existing populated single-school database
INSERT INTO schools (name)
SELECT COALESCE((SELECT app_name FROM settings ORDER BY id ASC LIMIT 1), 'Sekolah Default')
WHERE NOT EXISTS (SELECT 1 FROM schools)
  AND (
      EXISTS (SELECT 1 FROM users)
      OR EXISTS (SELECT 1 FROM settings)
      OR EXISTS (SELECT 1 FROM lessons)
      OR EXISTS (SELECT 1 FROM classrooms)
  );

-- Update users table for superadmin + school_id
DO $$
DECLARE
    con_name text;
BEGIN
    SELECT conname INTO con_name
    FROM pg_constraint
    WHERE conrelid = 'users'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%role%';
    IF con_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE users DROP CONSTRAINT %I', con_name);
    END IF;
END $$;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE users
SET school_id = (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
WHERE school_id IS NULL
  AND role IN ('admin', 'guru');

ALTER TABLE users
    ADD CONSTRAINT users_role_check CHECK (role IN ('superadmin', 'admin', 'guru'));

ALTER TABLE users
    ADD CONSTRAINT users_school_role_check CHECK (
        (role = 'superadmin' AND school_id IS NULL)
        OR (role IN ('admin', 'guru') AND school_id IS NOT NULL)
    );

CREATE INDEX IF NOT EXISTS users_school_id_idx ON users(school_id);

-- Settings per school
ALTER TABLE settings
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE settings
SET school_id = (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
WHERE school_id IS NULL;

ALTER TABLE settings
    ALTER COLUMN school_id SET NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'settings'::regclass AND conname = 'settings_school_id_key'
    ) THEN
        ALTER TABLE settings ADD CONSTRAINT settings_school_id_key UNIQUE (school_id);
    END IF;
END $$;

-- Lessons per school
ALTER TABLE lessons
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE lessons
SET school_id = (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
WHERE school_id IS NULL;

ALTER TABLE lessons
    ALTER COLUMN school_id SET NOT NULL;

ALTER TABLE lessons DROP CONSTRAINT IF EXISTS lessons_title_key;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'lessons'::regclass AND conname = 'lessons_school_id_title_key'
    ) THEN
        ALTER TABLE lessons ADD CONSTRAINT lessons_school_id_title_key UNIQUE (school_id, title);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS lessons_school_id_idx ON lessons(school_id);

-- Classrooms per school
ALTER TABLE classrooms
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE classrooms
SET school_id = (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
WHERE school_id IS NULL;

ALTER TABLE classrooms
    ALTER COLUMN school_id SET NOT NULL;

ALTER TABLE classrooms DROP CONSTRAINT IF EXISTS classrooms_title_key;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'classrooms'::regclass AND conname = 'classrooms_school_id_title_key'
    ) THEN
        ALTER TABLE classrooms ADD CONSTRAINT classrooms_school_id_title_key UNIQUE (school_id, title);
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS classrooms_school_id_idx ON classrooms(school_id);

-- Students per school (NISN remains globally unique for direct student login)
ALTER TABLE students
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE students s
SET school_id = COALESCE(
    (SELECT c.school_id FROM classrooms c WHERE c.id = s.classroom_id),
    (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
)
WHERE s.school_id IS NULL;

ALTER TABLE students
    ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX IF NOT EXISTS students_school_id_idx ON students(school_id);

-- Questions per school
ALTER TABLE questions
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE questions q
SET school_id = COALESCE(
    (SELECT l.school_id FROM lessons l WHERE l.id = q.lesson_id),
    (SELECT c.school_id FROM classrooms c WHERE c.id = q.classroom_id),
    (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
)
WHERE q.school_id IS NULL;

ALTER TABLE questions
    ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX IF NOT EXISTS questions_school_id_idx ON questions(school_id);

-- Exams per school
ALTER TABLE exams
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE exams e
SET school_id = COALESCE(
    (SELECT l.school_id FROM lessons l WHERE l.id = e.lesson_id),
    (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
)
WHERE e.school_id IS NULL;

ALTER TABLE exams
    ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX IF NOT EXISTS exams_school_id_idx ON exams(school_id);

-- Exam sessions per school
ALTER TABLE exam_sessions
    ADD COLUMN IF NOT EXISTS school_id BIGINT NULL REFERENCES schools(id) ON DELETE CASCADE;

UPDATE exam_sessions es
SET school_id = COALESCE(
    (SELECT e.school_id FROM exams e WHERE e.id = es.exam_id),
    (SELECT id FROM schools ORDER BY id ASC LIMIT 1)
)
WHERE es.school_id IS NULL;

ALTER TABLE exam_sessions
    ALTER COLUMN school_id SET NOT NULL;
CREATE INDEX IF NOT EXISTS exam_sessions_school_id_idx ON exam_sessions(school_id);
