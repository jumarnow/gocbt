package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestMilestone4ReportsMonitoringCardsAndSettings(t *testing.T) {
	srv, _ := setupTestServer(t)

	// Login Admin
	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "admin@admin.com", "password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var loginOut struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	adminToken := loginOut.Token

	// Seed lesson, classroom, student, uraian + pg questions, exam, session, enroll
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Biologi"})
	var lesson struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lesson))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", adminToken, map[string]string{"title": "XI IPA 1"})
	var class struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &class))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", adminToken, map[string]any{
		"name": "Siti", "nisn": "3001", "gender": "P", "classroom_id": class.ID,
		"password": "siti", "password_confirmation": "siti",
	})
	var student struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &student))

	qPG := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "pg", "question": "Sel?",
		"option_1": "Unit dasar", "option_2": "Batu", "answer": `["1"]`,
	})
	qEssay := createMultipartQuestion(t, srv.URL+"/api/admin/questions", adminToken, map[string]string{
		"lesson_id": fmt.Sprintf("%d", lesson.ID), "type": "uraian", "question": "Jelaskan mitosis!",
		"answer": `["Pembelahan sel"]`,
	})

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exams", adminToken, map[string]any{
		"title": "UH Biologi", "lesson_id": lesson.ID, "classroom_ids": []int64{class.ID},
		"duration": 45, "description": "Ulangan", "random_question": "N", "random_answer": "N", "show_answer": "Y",
		"question_weights": map[string]float64{"pg": 50, "uraian": 50},
	})
	require.Equal(t, http.StatusCreated, code)
	var exam struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &exam))

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exams/%d/assign-questions-manual", exam.ID), adminToken, map[string]any{
		"question_ids": []int64{qPG, qEssay},
	})
	require.Equal(t, http.StatusOK, code)

	now := time.Now()
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exam-sessions", adminToken, map[string]any{
		"title": "Sesi Siang", "exam_id": exam.ID,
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

	// Student starts exam & submits PG + Essay
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn": "3001", "password": "siti",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	studentToken := loginOut.Token

	_, res = doReq(t, http.MethodGet, srv.URL+"/api/student/dashboard", studentToken, nil)
	var dash []struct {
		ExamGroup struct{ ID int64 } `json:"exam_group"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &dash))
	egID := dash[0].ExamGroup.ID

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/student/exams/%d/start", egID), studentToken, map[string]string{"token": sess.Token})
	require.Equal(t, http.StatusOK, code)

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/student/exams/sync", studentToken, map[string]any{
		"exam_group_id": egID,
		"duration":      2600000,
		"answers": []map[string]any{
			{"question_id": qPG, "answer": "1"},
			{"question_id": qEssay, "answer": "Mitosis menghasilkan dua sel anakan identik"},
		},
	})
	require.Equal(t, http.StatusOK, code)

	// 1. Live Monitoring shows student online with 2/2 progress
	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/admin/monitoring/%d", sess.ID), adminToken, nil)
	require.Equal(t, http.StatusOK, code)
	var monOut struct {
		Stats struct {
			Online int `json:"online"`
		} `json:"stats"`
		Participants []struct {
			Status        string `json:"status"`
			GradeID       *int64 `json:"grade_id"`
			AnsweredCount int64  `json:"answered_count"`
		} `json:"participants"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &monOut))
	require.Equal(t, 1, monOut.Stats.Online)
	require.Len(t, monOut.Participants, 1)
	require.Equal(t, "online", monOut.Participants[0].Status)
	require.Equal(t, int64(2), monOut.Participants[0].AnsweredCount)
	gradeID := *monOut.Participants[0].GradeID

	// Force Finalize via Admin + Reset Student Login
	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/reports/finalize/%d", gradeID), adminToken, nil)
	require.Equal(t, http.StatusOK, code)

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/monitoring/reset-session/%d", student.ID), adminToken, nil)
	require.Equal(t, http.StatusOK, code)

	// 2. Reports & Manual Grading (PG=100*0.5=50, Essay graded 80*0.5=40 -> total 90)
	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/admin/reports/%d/analyze/%d", exam.ID, student.ID), adminToken, nil)
	require.Equal(t, http.StatusOK, code)
	var analyzeOut struct {
		PendingGrading int `json:"pending_grading"`
		Answers        []struct {
			ID       int64 `json:"id"`
			Question struct {
				Type string `json:"type"`
			} `json:"question"`
		} `json:"answers"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &analyzeOut))
	require.Equal(t, 1, analyzeOut.PendingGrading)

	var essayAnswerID int64
	for _, a := range analyzeOut.Answers {
		if a.Question.Type == "uraian" {
			essayAnswerID = a.ID
		}
	}
	require.NotZero(t, essayAnswerID)

	code, res = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/reports/%d/grade-answer", exam.ID), adminToken, map[string]any{
		"answer_id":    essayAnswerID,
		"manual_score": 80,
	})
	require.Equal(t, http.StatusOK, code)
	var gradeOut struct {
		Grade float64 `json:"grade"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &gradeOut))
	require.Equal(t, 90.0, gradeOut.Grade)

	// Export Excel Report
	expReq, _ := http.NewRequest(http.MethodGet, srv.URL+fmt.Sprintf("/api/admin/reports/export?exam_id=%d", exam.ID), nil)
	expReq.Header.Set("Authorization", "Bearer "+adminToken)
	expResp, err := http.DefaultClient.Do(expReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, expResp.StatusCode)
	expBytes, _ := io.ReadAll(expResp.Body)
	_ = expResp.Body.Close()
	xf, err := excelize.OpenReader(bytes.NewReader(expBytes))
	require.NoError(t, err)
	val, err := xf.GetCellValue("Laporan Nilai", "G5")
	require.NoError(t, err)
	require.Equal(t, "90", val)
	_ = xf.Close()

	// 3. Print Cards + QR Code
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/print-cards/data", adminToken, map[string]any{
		"student_ids": []int64{student.ID},
		"paper_size":  "F4",
	})
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, string(res.Data), "data:image/png;base64,")

	// 4. Dashboard Stats
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/dashboard", adminToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, string(res.Data), `"grade_distribution"`)

	// 5. Settings Update & Reset Data PIN verification
	var sBuf bytes.Buffer
	smw := multipart.NewWriter(&sBuf)
	_ = smw.WriteField("app_name", "SMAN 1 YUME")
	_ = smw.WriteField("enable_auto_block", "1")
	_ = smw.WriteField("enable_fullscreen", "1")
	_ = smw.Close()
	sReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/admin/settings", &sBuf)
	sReq.Header.Set("Content-Type", smw.FormDataContentType())
	sReq.Header.Set("Authorization", "Bearer "+adminToken)
	sResp, err := http.DefaultClient.Do(sReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, sResp.StatusCode)
	_ = sResp.Body.Close()

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/settings", adminToken, nil)
	require.Equal(t, http.StatusOK, code)
	var settingOut struct {
		EnableAutoBlock  bool `json:"enable_auto_block"`
		EnableFullscreen bool `json:"enable_fullscreen"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &settingOut))
	require.True(t, settingOut.EnableAutoBlock)
	require.True(t, settingOut.EnableFullscreen)

	// Wrong PIN rejected
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/settings/reset-data", adminToken, map[string]string{"pin": "0000"})
	require.Equal(t, http.StatusUnprocessableEntity, code)

	// Correct PIN resets academic data while keeping admin login intact
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/settings/reset-data", adminToken, map[string]string{"pin": "12345678"})
	require.Equal(t, http.StatusOK, code)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/students", adminToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(0), res.Meta.Total)
}
