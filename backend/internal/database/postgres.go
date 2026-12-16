package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"cbt-backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Connect initializes a pgxpool tuned for low-resource VPS deployments.
func Connect(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = cfg.DBMinConns
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return pool, nil
}

// Migrate runs embedded SQL migrations idempotently in lexical filename order.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var exists bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE filename = $1)`, name).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", name, err)
		}
		if exists {
			continue
		}

		sqlBytes, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration tx %s: %w", name, err)
		}

		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("execute migration %s: %w", name, err)
		}

		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (filename) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %s: %w", name, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
	}

	return nil
}

// SeedDefault ensures a default school, settings row, school admin, and superadmin exist.
func SeedDefault(ctx context.Context, pool *pgxpool.Pool, appName string) error {
	var defaultSchoolID int64
	err := pool.QueryRow(ctx, `SELECT id FROM schools ORDER BY id ASC LIMIT 1`).Scan(&defaultSchoolID)
	if err != nil {
		schoolName := strings.TrimSpace(appName)
		if schoolName == "" {
			schoolName = "Sekolah Default"
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO schools (name, is_active)
			VALUES ($1, TRUE)
			RETURNING id
		`, schoolName).Scan(&defaultSchoolID); err != nil {
			return fmt.Errorf("insert default school: %w", err)
		}
	}

	var settingCount int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM settings WHERE school_id = $1`, defaultSchoolID).Scan(&settingCount); err != nil {
		return fmt.Errorf("count settings: %w", err)
	}

	if settingCount == 0 {
		_, err := pool.Exec(ctx, `
			INSERT INTO settings (school_id, app_name, enable_min_time_submit, min_time_submit, enable_auto_block, enable_auto_refresh_token, auto_refresh_token_time)
			VALUES ($1, $2, FALSE, 0, FALSE, FALSE, 15)
		`, defaultSchoolID, appName)
		if err != nil {
			return fmt.Errorf("insert default settings: %w", err)
		}
	}

	var adminCount int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&adminCount); err != nil {
		return fmt.Errorf("count admin users: %w", err)
	}

	if adminCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash default admin password: %w", err)
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO users (school_id, name, email, role, password)
			VALUES ($1, $2, $3, 'admin', $4)
		`, defaultSchoolID, "Administrator", "admin@admin.com", string(hash))
		if err != nil {
			return fmt.Errorf("insert default admin: %w", err)
		}
	}

	var superAdminCount int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role = 'superadmin'`).Scan(&superAdminCount); err != nil {
		return fmt.Errorf("count superadmin users: %w", err)
	}

	if superAdminCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash default superadmin password: %w", err)
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO users (school_id, name, email, role, password)
			VALUES (NULL, $1, $2, 'superadmin', $3)
		`, "Back-Office Administrator", "superadmin@admin.com", string(hash))
		if err != nil {
			return fmt.Errorf("insert default superadmin: %w", err)
		}
	}

	return nil
}
