package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"cbt-backend/internal/domain"
	"cbt-backend/internal/grading"
	"github.com/stretchr/testify/require"
)

func TestAnswerEvaluatorAllSixTypes(t *testing.T) {
	// PG (including legacy double-encoded JSON)
	require.Equal(t, "Y", grading.EvaluateAnswer("pg", json.RawMessage(`"[\"1\"]"`), "1"))
	require.Equal(t, "N", grading.EvaluateAnswer("pg", json.RawMessage(`["1"]`), "2"))

	// PG Kompleks (order-independent set)
	require.Equal(t, "Y", grading.EvaluateAnswer("pg_kompleks", json.RawMessage(`["1","3","5"]`), []any{"5", "1", "3"}))
	require.Equal(t, "N", grading.EvaluateAnswer("pg_kompleks", json.RawMessage(`["1","3"]`), []any{"1"}))

	// Benar Salah
	require.Equal(t, "Y", grading.EvaluateAnswer("benar_salah", json.RawMessage(`["benar"]`), "True"))
	require.Equal(t, "Y", grading.EvaluateAnswer("benar_salah", json.RawMessage(`["salah"]`), "S"))
	require.Equal(t, "N", grading.EvaluateAnswer("benar_salah", json.RawMessage(`["benar"]`), "salah"))

	// Menjodohkan (order-independent pairs)
	matchKey := json.RawMessage(`[{"premis":"RAM","respon":"Sementara"},{"premis":"SSD","respon":"Permanen"}]`)
	require.Equal(t, "Y", grading.EvaluateAnswer("menjodohkan", matchKey, []any{
		map[string]any{"premis": "SSD", "respon": "Permanen"},
		map[string]any{"premis": "RAM", "respon": "Sementara"},
	}))

	// Isian (case-insensitive + synonyms)
	require.Equal(t, "Y", grading.EvaluateAnswer("isian", json.RawMessage(`["heksadesimal","hexadecimal"]`), " Hexadecimal "))
	require.Equal(t, "N", grading.EvaluateAnswer("isian", json.RawMessage(`["bit"]`), "byte"))

	// Uraian is manual only
	require.Equal(t, "N", grading.EvaluateAnswer("uraian", json.RawMessage(`["rubrik"]`), "rubrik"))
}

func createMultipartQuestion(t *testing.T, url, token string, fields map[string]string) int64 {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, url, &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var out apiResp
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	var q domain.Question
	require.NoError(t, json.Unmarshal(out.Data, &q))
	return q.ID
}

func TestMilestone3StudentExamFlow(t *testing.T) {
	srv, pool := setupTestServer(t)
	ctx := context.Background()

	// Admin login
	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "admin@admin.com", "password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var loginOut struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	adminToken := loginOut.Token

	// Create lesson, classroom, student
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Informatika"})
	var lesson struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lesson))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", adminToken, map[string]string{"title": "X-A"})
	var class struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &class))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", adminToken, map[string]any{
		"name": "Ahmad", "nisn": "2024001", "gender": "L", "classroom_id": class.ID,
		"password": "pass", "password_confirmation": "pass",
	})
	var student struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &student))

	// Create 4 questions (pg, pg_kompleks, benar_salah, menjodohkan)
	q1 := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "pg", "question": "CPU?",
		"option_1": "Otak", "option_2": "Layar", "answer": `["1"]`,
	})
	q2 := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "pg_kompleks", "question": "Input?",
		"option_1": "Keyboard", "option_2": "Monitor", "option_3": "Mouse", "answer": `["1","3"]`,
	})
	q3 := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "benar_salah", "question": "RAM volatile?",
		"answer": `["benar"]`,
	})
	q4 := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "menjodohkan", "question": "Pasangkan",
		"answer": `[{"premis":"RAM","respon":"Sementara"},{"premis":"SSD","respon":"Permanen"}]`,
	})

	// Create Exam with equal 25% weights for those 4 types
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exams", adminToken, map[string]any{
		"title":           "PAS Informatika",
		"lesson_id":       lesson.ID,
		"classroom_ids":   []int64{class.ID},
		"duration":        60,
		"description":     "Ujian",
		"random_question": "N",
		"random_answer":   "N",
		"show_answer":     "Y",
		"question_weights": map[string]float64{
			"pg": 25, "pg_kompleks": 25, "benar_salah": 25, "menjodohkan": 25, "isian": 0, "uraian": 0,
		},
	})
	require.Equal(t, http.StatusCreated, code)
	var exam struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &exam))

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exams/%d/assign-questions-manual", exam.ID), adminToken, map[string]any{
		"question_ids": []int64{q1, q2, q3, q4},
	})
	require.Equal(t, http.StatusOK, code)

	now := time.Now()
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exam-sessions", adminToken, map[string]any{
		"title": "Sesi Pagi", "exam_id": exam.ID,
		"start_time": now.Add(-5 * time.Minute).Format(time.RFC3339),
		"end_time":   now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, code)
	var sess struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &sess))

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exam-sessions/%d/enroll", sess.ID), adminToken, map[string]any{
		"student_ids": []int64{student.ID},
	})
	require.Equal(t, http.StatusCreated, code)

	// Student Login
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn": "2024001", "password": "pass",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	studentToken := loginOut.Token

	// 1. Dashboard
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/student/dashboard", studentToken, nil)
	require.Equal(t, http.StatusOK, code)
	var dash []struct {
		ExamGroup struct{ ID int64 } `json:"exam_group"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &dash))
	require.Len(t, dash, 1)
	egID := dash[0].ExamGroup.ID

	// 2. Wrong token fails, correct token starts exam (verify enable_fullscreen propagation)
	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/student/exams/%d/confirmation", egID), studentToken, nil)
	require.Equal(t, http.StatusOK, code)
	var confirmOut struct {
		EnableFullscreen bool `json:"enable_fullscreen"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &confirmOut))
	require.False(t, confirmOut.EnableFullscreen)

	_, err := pool.Exec(ctx, `UPDATE settings SET enable_fullscreen = TRUE`)
	require.NoError(t, err)

	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/student/exams/%d/confirmation", egID), studentToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &confirmOut))
	require.True(t, confirmOut.EnableFullscreen)

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/student/exams/%d/start", egID), studentToken, map[string]string{
		"token": "WRONG1",
	})
	require.Equal(t, http.StatusUnprocessableEntity, code)

	code, res = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/student/exams/%d/start", egID), studentToken, map[string]string{
		"token": sess.Token,
	})
	require.Equal(t, http.StatusOK, code)
	var startOut struct {
		EnableFullscreen bool `json:"enable_fullscreen"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &startOut))
	require.True(t, startOut.EnableFullscreen)

	// 3. One-time hydration workspace (verify answer keys NOT exposed, premises/responses present, enable_fullscreen propagated)
	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/student/exams/%d/workspace", egID), studentToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, string(res.Data), `"answer":`)
	require.Contains(t, string(res.Data), `"premises"`)
	require.Contains(t, string(res.Data), `"enable_fullscreen":true`)

	// 4. Sync batch answers (3 right, 1 wrong -> expected grade = 75.0)
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/exams/sync", studentToken, map[string]any{
		"exam_group_id": egID,
		"duration":      3500000,
		"answers": []map[string]any{
			{"question_id": q1, "answer": "1"},       // correct (25)
			{"question_id": q2, "answer": []string{"1", "3"}}, // correct (25)
			{"question_id": q3, "answer": "salah"},   // wrong (0)
			{"question_id": q4, "answer": []map[string]string{
				{"premis": "RAM", "respon": "Sementara"},
				{"premis": "SSD", "respon": "Permanen"},
			}}, // correct (25)
		},
	})
	require.Equal(t, http.StatusOK, code)
	var syncOut struct {
		SyncedCount int `json:"synced_count"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &syncOut))
	require.Equal(t, 4, syncOut.SyncedCount)

	// 5. Anti-cheat leave with auto-block enabled, then verify blocked & unblock
	_, err = pool.Exec(ctx, `UPDATE settings SET enable_auto_block = TRUE`)
	require.NoError(t, err)

	code, res = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/student/exams/%d/leave", egID), studentToken, map[string]any{
		"duration": 3490000,
	})
	require.Equal(t, http.StatusOK, code)
	var leaveOut struct {
		LeaveCount int  `json:"leave_count"`
		IsBlocked  bool `json:"is_blocked"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &leaveOut))
	require.Equal(t, 1, leaveOut.LeaveCount)
	require.True(t, leaveOut.IsBlocked)

	// Blocked student cannot sync or end
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/exams/sync", studentToken, map[string]any{
		"exam_group_id": egID,
	})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "EXAM_BLOCKED", res.Code)

	// Unblock via DB (admin unblock UI comes in Milestone 4) and test min_time_submit guard
	_, err = pool.Exec(ctx, `UPDATE grades SET is_blocked = FALSE`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE settings SET enable_min_time_submit = TRUE, min_time_submit = 10`)
	require.NoError(t, err)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/exams/end", studentToken, map[string]any{
		"exam_group_id": egID,
	})
	require.Equal(t, http.StatusUnprocessableEntity, code)
	require.Equal(t, "MIN_SUBMIT_TIME", res.Code)

	// Disable min_time_submit and finalize exam -> grade should be 75
	_, err = pool.Exec(ctx, `UPDATE settings SET enable_min_time_submit = FALSE`)
	require.NoError(t, err)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/exams/end", studentToken, map[string]any{
		"exam_group_id": egID,
		"duration":      3400000,
	})
	require.Equal(t, http.StatusOK, code)

	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/student/exams/%d/result", egID), studentToken, nil)
	require.Equal(t, http.StatusOK, code)
	var resultOut struct {
		Grade struct {
			TotalCorrect int     `json:"total_correct"`
			Grade        float64 `json:"grade"`
		} `json:"grade"`
		TypeBreakdown []struct {
			Type string `json:"type"`
		} `json:"type_breakdown"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &resultOut))
	require.Equal(t, 3, resultOut.Grade.TotalCorrect)
	require.Equal(t, 75.0, resultOut.Grade.Grade)
	require.Len(t, resultOut.TypeBreakdown, 4)
}
