package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMultiSchoolIsolationAndBackoffice(t *testing.T) {
	srv, _ := setupTestServer(t)

	// 1. Login as Back-Office Superadmin
	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "superadmin@admin.com",
		"password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var saLogin struct {
		Token string `json:"token"`
		User  struct {
			Role     string `json:"role"`
			SchoolID *int64 `json:"school_id"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &saLogin))
	require.Equal(t, "superadmin", saLogin.User.Role)
	require.Nil(t, saLogin.User.SchoolID)
	saToken := saLogin.Token

	// Superadmin cannot access school-scoped /api/admin endpoints
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/admin/lessons", saToken, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Default school admin cannot access /api/superadmin endpoints
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin@admin.com",
		"password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var defaultAdminLogin struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &defaultAdminLogin))
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/schools", defaultAdminLogin.Token, nil)
	require.Equal(t, http.StatusForbidden, code)

	// 2. Superadmin creates School A (max_students=2, active until next year) & School B (unlimited)
	nextYear := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name":         "SMA Negeri 1 Alpha",
		"code":         "SMA-A",
		"is_active":    true,
		"max_students": 2,
		"expired_at":   nextYear,
	})
	require.Equal(t, http.StatusCreated, code)
	var schoolA struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &schoolA))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name":      "SMA Negeri 2 Beta",
		"code":      "SMA-B",
		"is_active": true,
	})
	require.Equal(t, http.StatusCreated, code)
	var schoolB struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &schoolB))

	// Duplicate school code rejected
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name": "Duplicate Code School",
		"code": "sma-a",
	})
	require.Equal(t, http.StatusUnprocessableEntity, code)

	// 3. Superadmin creates School Administrators for School A and School B
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id":             schoolA.ID,
		"name":                  "Admin Alpha",
		"email":                 "admin-a@alpha.sch.id",
		"password":              "password123",
		"password_confirmation": "password123",
	})
	require.Equal(t, http.StatusCreated, code)

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id":             schoolB.ID,
		"name":                  "Admin Beta",
		"email":                 "admin-b@beta.sch.id",
		"password":              "password123",
		"password_confirmation": "password123",
	})
	require.Equal(t, http.StatusCreated, code)

	// Login both School Admins
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin-a@alpha.sch.id",
		"password": "password123",
	})
	require.Equal(t, http.StatusOK, code)
	var loginA struct {
		Token         string `json:"token"`
		SchoolSetting struct {
			AppName string `json:"app_name"`
		} `json:"school_setting"`
		License struct {
			MaxStudents *int `json:"max_students"`
		} `json:"license"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &loginA))
	require.Equal(t, "SMA Negeri 1 Alpha", loginA.SchoolSetting.AppName)
	require.NotNil(t, loginA.License.MaxStudents)
	require.Equal(t, 2, *loginA.License.MaxStudents)
	tokenA := loginA.Token

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin-b@beta.sch.id",
		"password": "password123",
	})
	require.Equal(t, http.StatusOK, code)
	var loginB struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &loginB))
	tokenB := loginB.Token

	// 4. Same lesson & classroom names are allowed across different schools
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", tokenA, map[string]string{"title": "Matematika"})
	require.Equal(t, http.StatusCreated, code)
	var lessonA struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lessonA))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", tokenB, map[string]string{"title": "Matematika"})
	require.Equal(t, http.StatusCreated, code)
	var lessonB struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lessonB))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", tokenA, map[string]string{"title": "X IPA 1"})
	require.Equal(t, http.StatusCreated, code)
	var classA struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &classA))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", tokenB, map[string]string{"title": "X IPA 1"})
	require.Equal(t, http.StatusCreated, code)
	var classB struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &classB))

	// 5. Cross-tenant isolation: Admin A cannot access, modify, or link School B's resources
	code, _ = doReq(t, http.MethodPut, srv.URL+fmt.Sprintf("/api/admin/lessons/%d", lessonB.ID), tokenA, map[string]string{"title": "Hacked"})
	require.Equal(t, http.StatusNotFound, code)

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/exams", tokenA, map[string]any{
		"title": "Cross School Exam", "lesson_id": lessonB.ID, "classroom_ids": []int64{classA.ID},
		"duration": 30, "description": "Test",
	})
	require.Equal(t, http.StatusUnprocessableEntity, code)

	// 6. Per-school student quota enforcement on School A (max_students = 2)
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", tokenA, map[string]any{
		"name": "Siswa A1", "nisn": "9001001", "gender": "L", "classroom_id": classA.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	require.Equal(t, http.StatusCreated, code)
	var stA1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &stA1))

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", tokenA, map[string]any{
		"name": "Siswa A2", "nisn": "9001002", "gender": "P", "classroom_id": classA.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	require.Equal(t, http.StatusCreated, code)

	// 3rd student in School A hits quota
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", tokenA, map[string]any{
		"name": "Siswa A3", "nisn": "9001003", "gender": "L", "classroom_id": classA.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "STUDENT_QUOTA_REACHED", res.Code)

	// School B (unlimited) can create students freely
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", tokenB, map[string]any{
		"name": "Siswa B1", "nisn": "9002001", "gender": "P", "classroom_id": classB.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	require.Equal(t, http.StatusCreated, code)
	var stB1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &stB1))

	// School A admin only sees 2 students, School B admin sees 1 student
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/students", tokenA, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(2), res.Meta.Total)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/students", tokenB, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(1), res.Meta.Total)

	// Student B1 logs in directly with NISN + password and receives School B settings
	var sBuf bytes.Buffer
	smw := multipart.NewWriter(&sBuf)
	_ = smw.WriteField("app_name", "Portal Ujian Beta")
	_ = smw.Close()
	sReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/admin/settings", &sBuf)
	sReq.Header.Set("Content-Type", smw.FormDataContentType())
	sReq.Header.Set("Authorization", "Bearer "+tokenB)
	sResp, err := http.DefaultClient.Do(sReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, sResp.StatusCode)
	_ = sResp.Body.Close()

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn":     "9002001",
		"password": "pass123",
	})
	require.Equal(t, http.StatusOK, code)
	var stLoginB struct {
		Token         string `json:"token"`
		SchoolSetting struct {
			AppName string `json:"app_name"`
		} `json:"school_setting"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &stLoginB))
	require.Equal(t, "Portal Ujian Beta", stLoginB.SchoolSetting.AppName)

	// 7. Per-school subscription expiration & deactivation
	code, _ = doReq(t, http.MethodPut, srv.URL+fmt.Sprintf("/api/superadmin/schools/%d", schoolA.ID), saToken, map[string]any{
		"name":         "SMA Negeri 1 Alpha",
		"code":         "SMA-A",
		"is_active":    true,
		"max_students": 2,
		"expired_at":   "2020-01-01",
	})
	require.Equal(t, http.StatusOK, code)

	// School A admin blocked on mutations, School B unaffected
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", tokenA, map[string]string{"title": "Fisika"})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "SUBSCRIPTION_EXPIRED", res.Code)

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", tokenB, map[string]string{"title": "Fisika"})
	require.Equal(t, http.StatusCreated, code)

	// Deactivate School A -> login & API blocked with SCHOOL_INACTIVE
	code, _ = doReq(t, http.MethodPut, srv.URL+fmt.Sprintf("/api/superadmin/schools/%d", schoolA.ID), saToken, map[string]any{
		"name":         "SMA Negeri 1 Alpha",
		"code":         "SMA-A",
		"is_active":    false,
		"max_students": 2,
		"expired_at":   nextYear,
	})
	require.Equal(t, http.StatusOK, code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin-a@alpha.sch.id",
		"password": "password123",
	})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "SCHOOL_INACTIVE", res.Code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn":     "9001001",
		"password": "pass123",
	})
	require.Equal(t, http.StatusForbidden, code)
	require.Equal(t, "SCHOOL_INACTIVE", res.Code)

	// Reactivate School A and test scoped ResetAcademicData (School B remains intact!)
	code, _ = doReq(t, http.MethodPut, srv.URL+fmt.Sprintf("/api/superadmin/schools/%d", schoolA.ID), saToken, map[string]any{
		"name":         "SMA Negeri 1 Alpha",
		"code":         "SMA-A",
		"is_active":    true,
		"max_students": 2,
		"expired_at":   nextYear,
	})
	require.Equal(t, http.StatusOK, code)

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/settings/reset-data", tokenA, map[string]string{"pin": "12345678"})
	require.Equal(t, http.StatusOK, code)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/students", tokenA, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(0), res.Meta.Total)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/admin/students", tokenB, nil)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, int64(1), res.Meta.Total)

	// 8. Back-office Dashboard summarizes all schools
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/dashboard", saToken, nil)
	require.Equal(t, http.StatusOK, code)
	var dash struct {
		TotalSchools      int64 `json:"total_schools"`
		TotalSchoolAdmins int64 `json:"total_school_admins"`
		TotalStudents     int64 `json:"total_students"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &dash))
	require.Equal(t, int64(3), dash.TotalSchools)
	require.Equal(t, int64(3), dash.TotalSchoolAdmins)
	require.Equal(t, int64(1), dash.TotalStudents)

	// 9. Superadmin System Metrics (CPU, RAM, Process, DB Pool) + RBAC check
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/system-metrics", defaultAdminLogin.Token, nil)
	require.Equal(t, http.StatusForbidden, code)

	code, res = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/system-metrics", saToken, nil)
	require.Equal(t, http.StatusOK, code)
	var sysMetrics struct {
		CPU struct {
			CoresLogical int `json:"cores_logical"`
		} `json:"cpu"`
		Memory struct {
			TotalBytes uint64 `json:"total_bytes"`
			UsedBytes  uint64 `json:"used_bytes"`
		} `json:"memory"`
		Process struct {
			PID        int32 `json:"pid"`
			Goroutines int   `json:"goroutines"`
		} `json:"process"`
		Database struct {
			MaxConns int32 `json:"max_conns"`
		} `json:"database"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &sysMetrics))
	require.Greater(t, sysMetrics.CPU.CoresLogical, 0)
	require.Greater(t, sysMetrics.Memory.TotalBytes, uint64(0))
	require.Greater(t, sysMetrics.Memory.UsedBytes, uint64(0))
	require.Greater(t, sysMetrics.Process.PID, int32(0))
	require.Greater(t, sysMetrics.Process.Goroutines, 0)
	require.Greater(t, sysMetrics.Database.MaxConns, int32(0))
}

func TestSuperAdminLiveExamMonitoring(t *testing.T) {
	srv, _ := setupTestServer(t)

	// Login superadmin
	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "superadmin@admin.com", "password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var saLogin struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &saLogin))
	saToken := saLogin.Token

	// Create 2 schools & admins
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name": "SMAN 1 Live", "code": "LIVE-1", "is_active": true,
	})
	require.Equal(t, http.StatusCreated, code)
	var sc1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &sc1))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name": "SMAN 2 Live", "code": "LIVE-2", "is_active": true,
	})
	require.Equal(t, http.StatusCreated, code)
	var sc2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &sc2))

	doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id": sc1.ID, "name": "Admin 1", "email": "a1@live.sch.id",
		"password": "password123", "password_confirmation": "password123",
	})
	doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id": sc2.ID, "name": "Admin 2", "email": "a2@live.sch.id",
		"password": "password123", "password_confirmation": "password123",
	})

	loginAdmin := func(email string) string {
		c, r := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
			"email": email, "password": "password123",
		})
		require.Equal(t, http.StatusOK, c)
		var out struct{ Token string }
		require.NoError(t, json.Unmarshal(r.Data, &out))
		return out.Token
	}
	t1 := loginAdmin("a1@live.sch.id")
	t2 := loginAdmin("a2@live.sch.id")

	// School admin forbidden from /api/superadmin/live-exams
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/live-exams", t1, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Setup School 1: lesson, classroom, 2 students, question, exam, 1 active session + 1 ended session
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", t1, map[string]string{"title": "Matematika"})
	var l1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &l1))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", t1, map[string]string{"title": "X IPA 1"})
	var c1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &c1))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", t1, map[string]any{
		"name": "Siswa Satu", "nisn": "81001", "gender": "L", "classroom_id": c1.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	var s1a struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &s1a))

	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", t1, map[string]any{
		"name": "Siswa Dua", "nisn": "81002", "gender": "P", "classroom_id": c1.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	var s1b struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &s1b))

	q1 := createMultipartQuestion(t, srv.URL+"/api/admin/questions", t1, map[string]string{
		"lesson_id": fmt.Sprintf("%d", l1.ID), "type": "pg", "question": "1+1?",
		"option_1": "2", "option_2": "3", "answer": `["1"]`,
	})
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exams", t1, map[string]any{
		"title": "UTS Math", "lesson_id": l1.ID, "classroom_ids": []int64{c1.ID},
		"duration": 60, "description": "UTS",
	})
	var e1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &e1))
	doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exams/%d/assign-questions-manual", e1.ID), t1, map[string]any{
		"question_ids": []int64{q1},
	})

	now := time.Now()
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exam-sessions", t1, map[string]any{
		"title": "Sesi Aktif 1", "exam_id": e1.ID,
		"start_time": now.Add(-10 * time.Minute).Format(time.RFC3339),
		"end_time":   now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, code)
	var sess1 struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &sess1))
	doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exam-sessions/%d/enroll", sess1.ID), t1, map[string]any{
		"student_ids": []int64{s1a.ID, s1b.ID},
	})

	// Expired session should not be counted
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/exam-sessions", t1, map[string]any{
		"title": "Sesi Lampau", "exam_id": e1.ID,
		"start_time": now.Add(-3 * time.Hour).Format(time.RFC3339),
		"end_time":   now.Add(-1 * time.Hour).Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, code)

	// Setup School 2: 1 active session with 1 enrolled student
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", t2, map[string]string{"title": "IPA"})
	var l2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &l2))
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", t2, map[string]string{"title": "X IPA 2"})
	var c2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &c2))
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", t2, map[string]any{
		"name": "Siswa Tiga", "nisn": "82001", "gender": "L", "classroom_id": c2.ID,
		"password": "pass123", "password_confirmation": "pass123",
	})
	var s2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &s2))
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exams", t2, map[string]any{
		"title": "UTS IPA", "lesson_id": l2.ID, "classroom_ids": []int64{c2.ID},
		"duration": 45, "description": "UTS",
	})
	var e2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &e2))
	_, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/exam-sessions", t2, map[string]any{
		"title": "Sesi Aktif 2", "exam_id": e2.ID,
		"start_time": now.Add(-5 * time.Minute).Format(time.RFC3339),
		"end_time":   now.Add(1 * time.Hour).Format(time.RFC3339),
	})
	var sess2 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &sess2))
	doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/admin/exam-sessions/%d/enroll", sess2.ID), t2, map[string]any{
		"student_ids": []int64{s2.ID},
	})

	// Student 81001 logs in and starts exam (marks in_progress + online heartbeat)
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/student/login", "", map[string]string{
		"nisn": "81001", "password": "pass123",
	})
	require.Equal(t, http.StatusOK, code)
	var st1Login struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &st1Login))

	_, res = doReq(t, http.MethodGet, srv.URL+"/api/student/dashboard", st1Login.Token, nil)
	var dash1 []struct {
		ExamGroup struct{ ID int64 } `json:"exam_group"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &dash1))
	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/student/exams/%d/start", dash1[0].ExamGroup.ID), st1Login.Token, map[string]string{
		"token": sess1.Token,
	})
	require.Equal(t, http.StatusOK, code)

	// Verify /api/superadmin/live-exams
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/live-exams", saToken, nil)
	require.Equal(t, http.StatusOK, code)
	var liveOut struct {
		Summary struct {
			ActiveSchoolsCount    int64 `json:"active_schools_count"`
			ActiveSessionsCount   int64 `json:"active_sessions_count"`
			EnrolledStudentsCount int64 `json:"enrolled_students_count"`
			InProgressCount       int64 `json:"in_progress_students_count"`
			OnlineStudentsCount   int64 `json:"online_students_count"`
		} `json:"summary"`
		Schools []struct {
			SchoolName          string `json:"school_name"`
			ActiveSessionsCount int64  `json:"active_sessions_count"`
			InProgressCount     int64  `json:"in_progress_students_count"`
			OnlineCount         int64  `json:"online_students_count"`
		} `json:"schools"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &liveOut))
	require.Equal(t, int64(2), liveOut.Summary.ActiveSchoolsCount)
	require.Equal(t, int64(2), liveOut.Summary.ActiveSessionsCount)
	require.Equal(t, int64(3), liveOut.Summary.EnrolledStudentsCount)
	require.Equal(t, int64(1), liveOut.Summary.InProgressCount)
	require.Equal(t, int64(1), liveOut.Summary.OnlineStudentsCount)
	require.Len(t, liveOut.Schools, 2)

	// Search query ?q=SMAN+1 filters down to 1 school
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/live-exams?q=SMAN%201", saToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &liveOut))
	require.Equal(t, int64(1), liveOut.Summary.ActiveSchoolsCount)
	require.Equal(t, "SMAN 1 Live", liveOut.Schools[0].SchoolName)
	require.Equal(t, int64(1), liveOut.Schools[0].InProgressCount)
	require.Equal(t, int64(1), liveOut.Schools[0].OnlineCount)
}

func TestSuperAdminServerMonitorProcesses(t *testing.T) {
	srv, _ := setupTestServer(t)

	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "superadmin@admin.com", "password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var saLogin struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &saLogin))
	saToken := saLogin.Token

	// Create a non-superadmin user to check RBAC enforcement
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name": "SMAN Monitor", "code": "MON-1", "is_active": true,
	})
	require.Equal(t, http.StatusCreated, code)
	var sc struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &sc))

	doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id": sc.ID, "name": "Admin Monitor", "email": "adm@mon.sch.id",
		"password": "password123", "password_confirmation": "password123",
	})
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "adm@mon.sch.id", "password": "password123",
	})
	require.Equal(t, http.StatusOK, code)
	var adminOut struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &adminOut))

	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/processes", adminOut.Token, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Verify /api/superadmin/system-metrics includes network & memory & cpu
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/system-metrics", saToken, nil)
	require.Equal(t, http.StatusOK, code)
	var metricsOut struct {
		CPU struct {
			CoresLogical int `json:"cores_logical"`
		} `json:"cpu"`
		Memory struct {
			TotalBytes uint64 `json:"total_bytes"`
		} `json:"memory"`
		Network struct {
			BytesRecv     uint64  `json:"bytes_recv"`
			BytesSent     uint64  `json:"bytes_sent"`
			RxBytesPerSec float64 `json:"rx_bytes_per_sec"`
			TxBytesPerSec float64 `json:"tx_bytes_per_sec"`
		} `json:"network"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &metricsOut))
	require.Positive(t, metricsOut.CPU.CoresLogical)
	require.Positive(t, metricsOut.Memory.TotalBytes)

	// Verify /api/superadmin/processes across all 4 sort keys
	type procItem struct {
		PID            int32   `json:"pid"`
		Name           string  `json:"name"`
		CPUPercent     float64 `json:"cpu_percent"`
		RSSBytes       uint64  `json:"rss_bytes"`
		NetConnections int     `json:"net_connections"`
	}
	type procResp struct {
		Total     int        `json:"total"`
		Filtered  int        `json:"filtered"`
		Returned  int        `json:"returned"`
		Sort      string     `json:"sort"`
		Order     string     `json:"order"`
		Processes []procItem `json:"processes"`
	}

	for _, tc := range []struct {
		sort  string
		order string
	}{
		{"name", "asc"},
		{"ram", "desc"},
		{"cpu", "desc"},
		{"network", "desc"},
	} {
		url := fmt.Sprintf("%s/api/superadmin/processes?sort=%s&order=%s&limit=25", srv.URL, tc.sort, tc.order)
		code, res = doReq(t, http.MethodGet, url, saToken, nil)
		require.Equal(t, http.StatusOK, code)

		var out procResp
		require.NoError(t, json.Unmarshal(res.Data, &out))
		require.Equal(t, tc.sort, out.Sort)
		require.Equal(t, tc.order, out.Order)
		require.NotEmpty(t, out.Processes)
		require.LessOrEqual(t, len(out.Processes), 25)

		for i := 1; i < len(out.Processes); i++ {
			prev, curr := out.Processes[i-1], out.Processes[i]
			switch tc.sort {
			case "name":
				require.LessOrEqual(t, strings.ToLower(prev.Name), strings.ToLower(curr.Name))
			case "ram":
				require.GreaterOrEqual(t, prev.RSSBytes, curr.RSSBytes)
			case "cpu":
				require.GreaterOrEqual(t, prev.CPUPercent, curr.CPUPercent)
			case "network":
				require.GreaterOrEqual(t, prev.NetConnections, curr.NetConnections)
			}
		}
	}
}

func TestSuperAdminImpersonateAndStopImpersonation(t *testing.T) {
	srv, _ := setupTestServer(t)

	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "superadmin@admin.com", "password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var saLogin struct {
		Token string `json:"token"`
		User  struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &saLogin))
	saToken := saLogin.Token

	// Stopping impersonation when not impersonating must fail
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/auth/stop-impersonation", saToken, nil)
	require.Equal(t, http.StatusBadRequest, code)

	// Create school and school admin
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/schools", saToken, map[string]any{
		"name": "SMAN Impersonate", "code": "IMP-1", "is_active": true,
	})
	require.Equal(t, http.StatusCreated, code)
	var sc struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &sc))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/superadmin/school-admins", saToken, map[string]any{
		"school_id": sc.ID, "name": "Admin Impersonate", "email": "admin@imp.sch.id",
		"password": "password123", "password_confirmation": "password123",
	})
	require.Equal(t, http.StatusCreated, code)
	var adm struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &adm))

	// Normal school admin cannot impersonate
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "admin@imp.sch.id", "password": "password123",
	})
	require.Equal(t, http.StatusOK, code)
	var admLogin struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &admLogin))

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/superadmin/school-admins/%d/impersonate", adm.ID), admLogin.Token, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Superadmin starts impersonation
	code, res = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/superadmin/school-admins/%d/impersonate", adm.ID), saToken, nil)
	require.Equal(t, http.StatusOK, code)
	var impResp struct {
		Token string `json:"token"`
		User  struct {
			ID               int64  `json:"id"`
			Role             string `json:"role"`
			SchoolID         *int64 `json:"school_id"`
			Impersonating    bool   `json:"impersonating"`
			ImpersonatorID   *int64 `json:"impersonator_id"`
			ImpersonatorName string `json:"impersonator_name"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &impResp))
	require.NotEmpty(t, impResp.Token)
	require.Equal(t, adm.ID, impResp.User.ID)
	require.Equal(t, "admin", impResp.User.Role)
	require.NotNil(t, impResp.User.SchoolID)
	require.Equal(t, sc.ID, *impResp.User.SchoolID)
	require.True(t, impResp.User.Impersonating)
	require.NotNil(t, impResp.User.ImpersonatorID)
	require.Equal(t, saLogin.User.ID, *impResp.User.ImpersonatorID)

	// /api/auth/me retains impersonating status & school admin can access /api/admin/dashboard
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/auth/me", impResp.Token, nil)
	require.Equal(t, http.StatusOK, code)
	var meResp struct {
		User struct {
			Role          string `json:"role"`
			Impersonating bool   `json:"impersonating"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &meResp))
	require.Equal(t, "admin", meResp.User.Role)
	require.True(t, meResp.User.Impersonating)

	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/admin/dashboard", impResp.Token, nil)
	require.Equal(t, http.StatusOK, code)

	// Impersonated token cannot access superadmin endpoints
	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/schools", impResp.Token, nil)
	require.Equal(t, http.StatusForbidden, code)

	// Stop impersonation restores superadmin access
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/stop-impersonation", impResp.Token, nil)
	require.Equal(t, http.StatusOK, code)
	var stopResp struct {
		Token string `json:"token"`
		User  struct {
			ID            int64  `json:"id"`
			Role          string `json:"role"`
			Impersonating bool   `json:"impersonating"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &stopResp))
	require.NotEmpty(t, stopResp.Token)
	require.Equal(t, saLogin.User.ID, stopResp.User.ID)
	require.Equal(t, "superadmin", stopResp.User.Role)
	require.False(t, stopResp.User.Impersonating)

	code, _ = doReq(t, http.MethodGet, srv.URL+"/api/superadmin/schools", stopResp.Token, nil)
	require.Equal(t, http.StatusOK, code)
}
