package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cbt-backend/internal/app"
	"cbt-backend/internal/cache"
	"cbt-backend/internal/config"
	"cbt-backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

type apiResp struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Code    string          `json:"code"`
	Data    json.RawMessage `json:"data"`
	Meta    *struct {
		Total int64 `json:"total"`
	} `json:"meta"`
}

func setupTestServer(t *testing.T, mutators ...func(*config.Config)) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	cfg := &config.Config{
		AppName:         "YUME CBT Test",
		AppPort:         "0",
		Timezone:        "Asia/Jakarta",
		Location:        time.FixedZone("WIB", 7*3600),
		ResetDataPIN:    "12345678",
		DatabaseURL:     "postgres://localhost:5432/cbt?sslmode=disable",
		DBMaxConns:      10,
		DBMinConns:      1,
		JWTSecret:       "test-jwt-secret-key",
		JWTExpiresHours: 2,
		StoragePath:     t.TempDir(),
	}
	for _, fn := range mutators {
		fn(cfg)
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg)
	require.NoError(t, err)

	require.NoError(t, database.Migrate(ctx, pool))

	// Clean tables for deterministic test run
	_, err = pool.Exec(ctx, `
		TRUNCATE TABLE grades, answers, exam_groups, exam_sessions, exam_questions, exams, questions,
		               classroom_exam, students, classrooms, lesson_user, lessons, users, settings
		RESTART IDENTITY CASCADE
	`)
	require.NoError(t, err)
	require.NoError(t, database.SeedDefault(ctx, pool, cfg.AppName))

	srv := httptest.NewServer(app.NewRouter(cfg, pool, cache.NewMemoryStore()))
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return srv, pool
}

func doReq(t *testing.T, method, url, token string, body any) (int, apiResp) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	var out apiResp
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestMilestone1EndToEnd(t *testing.T) {
	srv, _ := setupTestServer(t)

	// 1. Health & Public Settings
	code, res := doReq(t, http.MethodGet, srv.URL+"/api/health", "", nil)
	require.Equal(t, http.StatusOK, code)
	require.True(t, res.Success)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/public/settings", "", nil)
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, string(res.Data), "YUME CBT Test")

	// 2. Admin Login
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin@admin.com",
		"password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var loginData struct {
		Token string `json:"token"`
		User  struct {
			Role string `json:"role"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &loginData))
	require.Equal(t, "admin", loginData.User.Role)
	adminToken := loginData.Token

	// 3. Create Lessons & Classrooms
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Informatika"})
	require.Equal(t, http.StatusCreated, code)
	var lesson1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lesson1))

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Matematika"})
	require.Equal(t, http.StatusCreated, code)

	// Duplicate lesson should fail with 422
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "informatika"})
	require.Equal(t, http.StatusUnprocessableEntity, code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", adminToken, map[string]string{"title": "X IPA 1"})
	require.Equal(t, http.StatusCreated, code)
	var class1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &class1))

	// 4. Create Teacher (Guru) assigned only to lesson1, verify RBAC & scoping
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/users", adminToken, map[string]any{
		"name":                  "Guru Informatika",
		"email":                 "guru@test.com",
		"password":              "secret123",
		"password_confirmation": "secret123",
		"lesson_ids":            []int64{lesson1.ID},
	})
	require.Equal(t, http.StatusCreated, code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "guru@test.com",
		"password": "secret123",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginData))
	guruToken := loginData.Token

	// Guru cannot access admin routes
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/admin/lessons", guruToken, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Guru sees only 1 assigned lesson
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/guru/lessons", guruToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(1), res.Meta.Total)

	// 5. Create Student & Test Single-Session Lock
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", adminToken, map[string]any{
		"name":                  "Ahmad Fauzi",
		"nisn":                  "2024001",
		"gender":                "L",
		"classroom_id":          class1.ID,
		"password":              "pass123",
		"password_confirmation": "pass123",
	})
	require.Equal(t, http.StatusCreated, code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn":     "2024001",
		"password": "pass123",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginData))
	studentToken1 := loginData.Token

	// Token 1 works
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/auth/me", studentToken1, nil)
	require.Equal(t, http.StatusOK, code)

	// Second login on another device kicks Token 1
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn":     "2024001",
		"password": "pass123",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginData))
	studentToken2 := loginData.Token

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/auth/me", studentToken1, nil)
	require.Equal(t, http.StatusUnauthorized, code)
	require.Equal(t, "SESSION_CONFLICT", res.Code)

	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/auth/me", studentToken2, nil)
	require.Equal(t, http.StatusOK, code)

	// 6. Excel Student Import
	xlsx := excelize.NewFile()
	sheet := xlsx.GetSheetName(0)
	_ = xlsx.SetSheetRow(sheet, "A1", &[]any{"nisn", "name", "password", "gender", "classroom"})
	_ = xlsx.SetSheetRow(sheet, "A2", &[]any{"2024002", "Budi Santoso", "pass123", "L", "X IPA 1"})
	_ = xlsx.SetSheetRow(sheet, "A3", &[]any{"2024001", "Duplicate NISN", "pass123", "L", "X IPA 1"})
	var xlsxBuf bytes.Buffer
	require.NoError(t, xlsx.Write(&xlsxBuf))

	var bodyBuf bytes.Buffer
	mw := multipart.NewWriter(&bodyBuf)
	fw, err := mw.CreateFormFile("file", "students.xlsx")
	require.NoError(t, err)
	_, err = fw.Write(xlsxBuf.Bytes())
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/admin/students/import", &bodyBuf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var importOut apiResp
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&importOut))
	var importResult struct {
		RowsImported int      `json:"rows_imported"`
		Errors       []string `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(importOut.Data, &importResult))
	require.Equal(t, 1, importResult.RowsImported)
	require.Len(t, importResult.Errors, 1)
}

func TestSubscriptionExpiredGuard(t *testing.T) {
	srv, _ := setupTestServer(t, func(c *config.Config) {
		c.ExpiredAtRaw = "2020-01-01"
	})

	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin@admin.com",
		"password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var loginData struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &loginData))

	// Mutating request should be blocked with 403 SUBSCRIPTION_EXPIRED
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", loginData.Token, map[string]string{"title": "Biologi"})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "SUBSCRIPTION_EXPIRED", res.Code)
}
