package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	AppName           string
	AppPort           string
	Timezone          string
	Location          *time.Location
	ExpiredAtRaw      string
	MaxStudents       *int
	ResetDataPIN      string
	DatabaseURL       string
	DBMaxConns        int32
	DBMinConns        int32
	JWTSecret         string
	JWTExpiresHours   int
	StoragePath       string
	FrontendDistPath  string
	CORSAllowedOrigin string
}

// Load reads .env (if present) and parses environment variables with safe defaults.
func Load() *Config {
	_ = godotenv.Load()

	tz := getEnv("APP_TIMEZONE", "Asia/Jakarta")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}

	var maxStudents *int
	if raw := strings.TrimSpace(os.Getenv("APP_MAX_STUDENTS")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			maxStudents = &v
		}
	}

	return &Config{
		AppName:           getEnv("APP_NAME", "YUME CBT"),
		AppPort:           getEnv("APP_PORT", "8080"),
		Timezone:          tz,
		Location:          loc,
		ExpiredAtRaw:      strings.TrimSpace(os.Getenv("APP_EXPIRED_AT")),
		MaxStudents:       maxStudents,
		ResetDataPIN:      getEnv("RESET_DATA_PIN", "12345678"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://localhost:5432/cbt?sslmode=disable"),
		DBMaxConns:        int32(getEnvInt("DB_MAX_CONNS", 20)),
		DBMinConns:        int32(getEnvInt("DB_MIN_CONNS", 2)),
		JWTSecret:         getEnv("JWT_SECRET", "dev-cbt-super-secret-jwt-key-2026"),
		JWTExpiresHours:   getEnvInt("JWT_EXPIRES_HOURS", 12),
		StoragePath:       getEnv("STORAGE_PATH", "./storage"),
		FrontendDistPath:  strings.TrimSpace(os.Getenv("FRONTEND_DIST_PATH")),
		CORSAllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}
