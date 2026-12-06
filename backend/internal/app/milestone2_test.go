package app_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func createTinyPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func createSampleDocxWithOMML(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	docXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
            xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math">
  <w:body>
    <w:tbl>
      <w:tr>
        <w:tc><w:p><w:r><w:t>lesson</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>type</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>question</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>option_1</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>option_2</w:t></w:r></w:p></w:tc>
        <w:tc><w:r><w:t>answer</w:t></w:r></w:tc>
      </w:tr>
      <w:tr>
        <w:tc><w:p><w:r><w:t>Matematika</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>pg</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>Hitung nilai </w:t></w:r><m:oMath><m:f><m:num><m:r><m:t>1</m:t></m:r></m:num><m:den><m:r><m:t>2</m:t></m:r></m:den></m:f></m:oMath></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>0.5</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc>
      </w:tr>
    </w:tbl>
  </w:body>
</w:document>`

	// Fix row 1 header cell to wrap <w:p> cleanly
	docXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
            xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math">
  <w:body>
    <w:tbl>
      <w:tr>
        <w:tc><w:p><w:r><w:t>lesson</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>type</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>question</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>option_1</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>option_2</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>answer</w:t></w:r></w:p></w:tc>
      </w:tr>
      <w:tr>
        <w:tc><w:p><w:r><w:t>Matematika</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>pg</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>Hitung nilai </w:t></w:r><m:oMath><m:f><m:num><m:r><m:t>1</m:t></m:r></m:num><m:den><m:r><m:t>2</m:t></m:r></m:den></m:f></m:oMath></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>0.5</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc>
      </w:tr>
    </w:tbl>
  </w:body>
</w:document>`

	w, err := zw.Create("word/document.xml")
	require.NoError(t, err)
	_, err = w.Write([]byte(docXML))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestMilestone2QuestionBankExamsAndSessions(t *testing.T) {
	srv, pool := setupTestServer(t)
	ctx := context.Background()

	// Admin login
	code, res := doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email":    "admin@admin.com",
		"password": "password",
	})
	require.Equal(t, http.StatusOK, code)
	var loginOut struct{ Token string }
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	adminToken := loginOut.Token

	// Seed lesson, classroom, student, teacher
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Matematika"})
	require.Equal(t, http.StatusCreated, code)
	var lessonMath struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lessonMath))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/lessons", adminToken, map[string]string{"title": "Fisika"})
	require.Equal(t, http.StatusCreated, code)
	var lessonPhys struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &lessonPhys))

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/admin/classrooms", adminToken, map[string]string{"title": "X IPA 1"})
	require.Equal(t, http.StatusCreated, code)
	var class1 struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &class1))

	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/students", adminToken, map[string]any{
		"name": "Siswa 1", "nisn": "9001", "gender": "L", "classroom_id": class1.ID,
		"password": "123", "password_confirmation": "123",
	})
	require.Equal(t, http.StatusCreated, code)

	// Teacher scoped only to Matematika
	code, _ = doReq(t, http.MethodPost, srv.URL+"/api/admin/users", adminToken, map[string]any{
		"name": "Guru Math", "email": "math@test.com", "password": "password123",
		"password_confirmation": "password123", "lesson_ids": []int64{lessonMath.ID},
	})
	require.Equal(t, http.StatusCreated, code)

	code, res = doReq(t, http.MethodPost, srv.URL+"/api/auth/login", "", map[string]string{
		"email": "math@test.com", "password": "password123",
	})
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(res.Data, &loginOut))
	guruToken := loginOut.Token

	// 1. Editor Image Upload
	pngBytes := createTinyPNGBytes(t)
	var upBuf bytes.Buffer
	mw := multipart.NewWriter(&upBuf)
	fw, _ := mw.CreateFormFile("image", "tiny.png")
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/editor/upload-image", &upBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+guruToken)
	upResp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, upResp.StatusCode)
	_ = upResp.Body.Close()

	// 2. Create Question with inline base64 image -> physical file extraction
	var qBuf bytes.Buffer
	qmw := multipart.NewWriter(&qBuf)
	_ = qmw.WriteField("lesson_id", fmt.Sprintf("%d", lessonMath.ID))
	_ = qmw.WriteField("type", "pg")
	_ = qmw.WriteField("difficulty", "mudah")
	b64Img := base64.StdEncoding.EncodeToString(pngBytes)
	_ = qmw.WriteField("question", `<p>Soal bergambar <img src="data:image/png;base64,`+b64Img+`"></p>`)
	_ = qmw.WriteField("option_1", "A")
	_ = qmw.WriteField("option_2", "B")
	_ = qmw.WriteField("answer", `["1"]`)
	_ = qmw.Close()

	qReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/guru/questions", &qBuf)
	qReq.Header.Set("Content-Type", qmw.FormDataContentType())
	qReq.Header.Set("Authorization", "Bearer "+guruToken)
	qResp, err := http.DefaultClient.Do(qReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, qResp.StatusCode)
	var qCreated apiResp
	require.NoError(t, json.NewDecoder(qResp.Body).Decode(&qCreated))
	_ = qResp.Body.Close()
	require.Contains(t, string(qCreated.Data), "/storage/questions/")
	require.NotContains(t, string(qCreated.Data), "data:image/png;base64")

	// Guru cannot create question for Fisika (not assigned)
	var fBuf bytes.Buffer
	fmw := multipart.NewWriter(&fBuf)
	_ = fmw.WriteField("lesson_id", fmt.Sprintf("%d", lessonPhys.ID))
	_ = fmw.WriteField("type", "pg")
	_ = fmw.WriteField("question", "Soal Fisika")
	_ = fmw.Close()
	fReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/guru/questions", &fBuf)
	fReq.Header.Set("Content-Type", fmw.FormDataContentType())
	fReq.Header.Set("Authorization", "Bearer "+guruToken)
	fResp, err := http.DefaultClient.Do(fReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, fResp.StatusCode)
	_ = fResp.Body.Close()

	// 3. Excel Question Import (menjodohkan & benar_salah)
	xlsx := excelize.NewFile()
	sh := xlsx.GetSheetName(0)
	_ = xlsx.SetSheetRow(sh, "A1", &[]any{"lesson", "classroom", "type", "difficulty", "kompetensi", "question", "option_1", "option_2", "answer"})
	_ = xlsx.SetSheetRow(sh, "A2", &[]any{"instr"})
	_ = xlsx.SetSheetRow(sh, "A3", &[]any{""})
	_ = xlsx.SetSheetRow(sh, "A4", &[]any{"Matematika", "", "benar_salah", "easy", "KD 1", "2+2=4", "", "", "Benar"})
	_ = xlsx.SetSheetRow(sh, "A5", &[]any{"Matematika", "X IPA 1", "menjodohkan", "medium", "KD 2", "Pasangkan", "", "", "2x2 = 4 | 3x3 = 9"})
	var xBuf bytes.Buffer
	require.NoError(t, xlsx.Write(&xBuf))

	var ixBuf bytes.Buffer
	ixmw := multipart.NewWriter(&ixBuf)
	ixfw, _ := ixmw.CreateFormFile("file", "questions.xlsx")
	_, _ = ixfw.Write(xBuf.Bytes())
	_ = ixmw.Close()
	ixReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/guru/questions/import", &ixBuf)
	ixReq.Header.Set("Content-Type", ixmw.FormDataContentType())
	ixReq.Header.Set("Authorization", "Bearer "+guruToken)
	ixResp, err := http.DefaultClient.Do(ixReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, ixResp.StatusCode)
	var ixOut apiResp
	require.NoError(t, json.NewDecoder(ixResp.Body).Decode(&ixOut))
	_ = ixResp.Body.Close()
	var ixResult struct {
		Imported int      `json:"imported"`
		Errors   []string `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(ixOut.Data, &ixResult))
	require.Equal(t, 2, ixResult.Imported)
	require.Empty(t, ixResult.Errors)

	// 3b. Styled Question Excel Format download + round-trip import check
	qFmtReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/admin/questions/export-format", nil)
	qFmtReq.Header.Set("Authorization", "Bearer "+adminToken)
	qFmtResp, err := http.DefaultClient.Do(qFmtReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, qFmtResp.StatusCode)
	qFmtBytes, err := io.ReadAll(qFmtResp.Body)
	require.NoError(t, err)
	_ = qFmtResp.Body.Close()

	qFmtBook, err := excelize.OpenReader(bytes.NewReader(qFmtBytes))
	require.NoError(t, err)
	defer func() { _ = qFmtBook.Close() }()
	require.Equal(t, []string{"Format Import Soal", "Panduan dan Referensi"}, qFmtBook.GetSheetList())

	qFmtRows, err := qFmtBook.GetRows("Format Import Soal")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(qFmtRows), 9)
	require.Equal(t, "lesson", qFmtRows[0][0])
	require.Equal(t, "answer", qFmtRows[0][11])

	qhStyleID, err := qFmtBook.GetCellStyle("Format Import Soal", "A1")
	require.NoError(t, err)
	qhStyle, err := qFmtBook.GetStyle(qhStyleID)
	require.NoError(t, err)
	require.True(t, qhStyle.Font.Bold)
	require.Contains(t, qhStyle.Fill.Color, "1E3A8A")

	qColW, err := qFmtBook.GetColWidth("Format Import Soal", "F")
	require.NoError(t, err)
	require.GreaterOrEqual(t, qColW, 40.0)

	qPanes, err := qFmtBook.GetPanes("Format Import Soal")
	require.NoError(t, err)
	require.True(t, qPanes.Freeze)
	require.Equal(t, 3, qPanes.YSplit)

	qDvs, err := qFmtBook.GetDataValidations("Format Import Soal")
	require.NoError(t, err)
	require.Len(t, qDvs, 4)

	// Round-trip import the 6 sample questions for Matematika (guru scoped to Matematika)
	for r := 4; r <= 9; r++ {
		_ = qFmtBook.SetCellStr("Format Import Soal", fmt.Sprintf("A%d", r), "Matematika")
	}
	var rtQBuf bytes.Buffer
	require.NoError(t, qFmtBook.Write(&rtQBuf))

	var rtIxBuf bytes.Buffer
	rtIxMw := multipart.NewWriter(&rtIxBuf)
	rtIxFw, _ := rtIxMw.CreateFormFile("file", "format-import-bank-soal.xlsx")
	_, _ = rtIxFw.Write(rtQBuf.Bytes())
	_ = rtIxMw.Close()
	rtIxReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/guru/questions/import", &rtIxBuf)
	rtIxReq.Header.Set("Content-Type", rtIxMw.FormDataContentType())
	rtIxReq.Header.Set("Authorization", "Bearer "+guruToken)
	rtIxResp, err := http.DefaultClient.Do(rtIxReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rtIxResp.StatusCode)
	var rtIxOut apiResp
	require.NoError(t, json.NewDecoder(rtIxResp.Body).Decode(&rtIxOut))
	_ = rtIxResp.Body.Close()
	var rtIxResult struct {
		Imported int      `json:"imported"`
		Errors   []string `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(rtIxOut.Data, &rtIxResult))
	require.Equal(t, 6, rtIxResult.Imported)
	require.Empty(t, rtIxResult.Errors)

	// 4. Word (.docx) Import with OMML -> LaTeX
	docxBytes := createSampleDocxWithOMML(t)
	var wBuf bytes.Buffer
	wmw := multipart.NewWriter(&wBuf)
	wfw, _ := wmw.CreateFormFile("file", "soal.docx")
	_, _ = wfw.Write(docxBytes)
	_ = wmw.Close()
	wReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/guru/questions/import-word", &wBuf)
	wReq.Header.Set("Content-Type", wmw.FormDataContentType())
	wReq.Header.Set("Authorization", "Bearer "+guruToken)
	wResp, err := http.DefaultClient.Do(wReq)
	require.NoError(t, err)
	var wOut apiResp
	require.NoError(t, json.NewDecoder(wResp.Body).Decode(&wOut))
	_ = wResp.Body.Close()
	require.Equal(t, http.StatusOK, wResp.StatusCode, "import-word msg: %s", wOut.Message)
	var wResult struct {
		Imported int `json:"imported"`
	}
	require.NoError(t, json.Unmarshal(wOut.Data, &wResult))
	require.Equal(t, 1, wResult.Imported)

	// Verify LaTeX saved in question text
	code, res = doReq(t, http.MethodGet, srv.URL+"/api/guru/questions?q=Hitung", guruToken, nil)
	require.Equal(t, http.StatusOK, code)
	require.Contains(t, string(res.Data), `\frac{1}{2}`)

	// 5. Create Exam + Assign Random Questions + Create Session + Lazy Auto-Refresh Token + Enroll Student
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/guru/exams", guruToken, map[string]any{
		"title":           "UTS Matematika",
		"lesson_id":       lessonMath.ID,
		"classroom_ids":   []int64{class1.ID},
		"duration":        60,
		"description":     "Ujian Tengah Semester",
		"random_question": "Y",
		"random_answer":   "Y",
		"show_answer":     "Y",
	})
	require.Equal(t, http.StatusCreated, code)
	var examOut struct{ ID int64 }
	require.NoError(t, json.Unmarshal(res.Data, &examOut))

	code, res = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/guru/exams/%d/assign-questions-random", examOut.ID), guruToken, map[string]any{
		"question_count":  3,
		"classroom_id":    fmt.Sprintf("%d", class1.ID),
		"include_general": true,
	})
	require.Equal(t, http.StatusOK, code)
	var assignRes struct{ Added int }
	require.NoError(t, json.Unmarshal(res.Data, &assignRes))
	require.Equal(t, 3, assignRes.Added)

	// Create Exam Session
	now := time.Now()
	code, res = doReq(t, http.MethodPost, srv.URL+"/api/guru/exam-sessions", guruToken, map[string]any{
		"title":      "Sesi 1",
		"exam_id":    examOut.ID,
		"start_time": now.Add(-10 * time.Minute).Format(time.RFC3339),
		"end_time":   now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, code)
	var sessOut struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &sessOut))
	require.Len(t, sessOut.Token, 6)

	// Enable auto-refresh token & backdate token_last_refreshed_at to verify lazy refresh
	_, err = pool.Exec(ctx, `UPDATE settings SET enable_auto_refresh_token = TRUE, auto_refresh_token_time = 5`)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE exam_sessions SET token_last_refreshed_at = NOW() - INTERVAL '10 minutes' WHERE id = $1`, sessOut.ID)
	require.NoError(t, err)

	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/guru/exam-sessions/%d", sessOut.ID), guruToken, nil)
	require.Equal(t, http.StatusOK, code)
	var sessDetail struct {
		Session struct {
			Token string `json:"token"`
		} `json:"session"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &sessDetail))
	require.NotEqual(t, sessOut.Token, sessDetail.Session.Token)

	// Enroll Student
	code, res = doReq(t, http.MethodGet, srv.URL+fmt.Sprintf("/api/guru/exam-sessions/%d/enroll", sessOut.ID), guruToken, nil)
	require.Equal(t, http.StatusOK, code)
	var enrollableOut struct {
		Students []struct{ ID int64 } `json:"students"`
	}
	require.NoError(t, json.Unmarshal(res.Data, &enrollableOut))
	require.Len(t, enrollableOut.Students, 1)

	code, _ = doReq(t, http.MethodPost, srv.URL+fmt.Sprintf("/api/guru/exam-sessions/%d/enroll", sessOut.ID), guruToken, map[string]any{
		"student_ids": []int64{enrollableOut.Students[0].ID},
	})
	require.Equal(t, http.StatusCreated, code)
}
