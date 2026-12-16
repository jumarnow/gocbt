package service

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"path"
	"strconv"
	"strings"

	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
	"github.com/xuri/excelize/v2"
)

type QuestionImportResult struct {
	Imported int      `json:"imported"`
	Errors   []string `json:"errors"`
}

type QuestionImportService struct {
	qRepo      *repository.QuestionRepository
	masterRepo *repository.MasterRepository
	storage    *StorageService
}

func NewQuestionImportService(
	qRepo *repository.QuestionRepository,
	masterRepo *repository.MasterRepository,
	storage *StorageService,
) *QuestionImportService {
	return &QuestionImportService{
		qRepo:      qRepo,
		masterRepo: masterRepo,
		storage:    storage,
	}
}

const (
	questionDataSheetName  = "Format Import Soal"
	questionGuideSheetName = "Panduan dan Referensi"
)

func (s *QuestionImportService) GenerateExcelFormat(ctx context.Context, schoolID int64) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := questionDataSheetName
	if err := f.SetSheetName(f.GetSheetName(0), sheet); err != nil {
		return nil, err
	}

	lessons, err := s.masterRepo.ListAllLessons(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	classrooms, err := s.masterRepo.ListAllClassrooms(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	firstLesson := "Informatika"
	if len(lessons) > 0 {
		firstLesson = lessons[0].Title
	}

	if err := buildQuestionDataSheet(f, sheet, firstLesson); err != nil {
		return nil, err
	}

	lessonRef, classroomRef, err := buildQuestionGuideSheet(f, questionGuideSheetName, lessons, classrooms)
	if err != nil {
		return nil, err
	}

	if lessonRef != "" {
		dvLesson := excelize.NewDataValidation(true)
		dvLesson.Sqref = "A4:A500"
		dvLesson.SetSqrefDropList(lessonRef)
		dvLesson.SetInput("Mata Pelajaran", "Pilih nama mapel terdaftar pada sheet Panduan dan Referensi.")
		if err := f.AddDataValidation(sheet, dvLesson); err != nil {
			return nil, err
		}
	}
	if classroomRef != "" {
		dvClass := excelize.NewDataValidation(true)
		dvClass.Sqref = "B4:B500"
		dvClass.SetSqrefDropList(classroomRef)
		dvClass.SetInput("Kelas (Opsional)", "Pilih nama kelas atau kosongkan untuk soal Umum.")
		if err := f.AddDataValidation(sheet, dvClass); err != nil {
			return nil, err
		}
	}

	f.SetActiveSheet(0)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildQuestionDataSheet(f *excelize.File, sheet, sampleLesson string) error {
	rows := [][]any{
		{"lesson", "classroom", "type", "difficulty", "kompetensi", "question", "option_1", "option_2", "option_3", "option_4", "option_5", "answer"},
		{
			"Nama Mapel (misal: Matematika) atau ID Mapel",
			"Nama Kelas (opsional, kosongkan jika Umum)",
			"pg / pg_kompleks / benar_salah / menjodohkan / isian / uraian",
			"mudah / sedang / sulit",
			"Kompetensi Dasar (opsional)",
			"Teks soal lengkap (dukung $rumus$ LaTeX)",
			"Teks pilihan A",
			"Teks pilihan B",
			"Teks pilihan C",
			"Teks pilihan D",
			"Teks pilihan E (opsional)",
			"Kunci: 1-5, 1,3,5, Benar/Salah, teks essay, atau Premis = Respon | ...",
		},
		{"", "", "", "", "", "", "", "", "", "", "", ""},
		{sampleLesson, "", "pg", "mudah", "KD 3.1", "Komponen otak utama komputer adalah...", "CPU", "RAM", "HDD", "PSU", "", "1"},
		{sampleLesson, "", "pg_kompleks", "sedang", "KD 3.2", "Manakah perangkat input komputer?", "Keyboard", "Monitor", "Mouse", "Speaker", "", "1,3"},
		{sampleLesson, "", "benar_salah", "mudah", "KD 3.3", "RAM bersifat volatile (hilang saat listrik mati).", "", "", "", "", "", "Benar"},
		{sampleLesson, "", "menjodohkan", "sedang", "KD 3.4", "Jodohkan ekstensi berkas dengan aplikasinya!", "", "", "", "", "", ".docx = Word | .xlsx = Excel | .pptx = PowerPoint"},
		{sampleLesson, "", "isian", "mudah", "KD 3.5", "Satuan data terkecil bernilai 0 atau 1 disebut...", "", "", "", "", "", "bit"},
		{sampleLesson, "", "uraian", "sulit", "KD 4.1", "Jelaskan perbedaan RAM dan ROM!", "", "", "", "", "", "Rubrik: RAM volatile, ROM non-volatile"},
	}

	for idx, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, idx+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}

	colWidths := map[string]float64{
		"A": 22,
		"B": 18,
		"C": 16,
		"D": 14,
		"E": 20,
		"F": 44,
		"G": 18,
		"H": 18,
		"I": 18,
		"J": 18,
		"K": 18,
		"L": 36,
	}
	for col, w := range colWidths {
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return err
		}
	}

	// Preserve text values (like "1,3", "01", or numeric classroom/lesson IDs)
	textColStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return err
	}
	for _, col := range []string{"A", "B", "E", "L"} {
		if err := f.SetColStyle(sheet, col, textColStyle); err != nil {
			return err
		}
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1E3A8A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#1E40AF"),
	})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "L1", headerStyle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 30); err != nil {
		return err
	}

	instrStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9.5, Color: "#1E3A8A", Italic: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#EFF6FF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border:    excelThinBorders("#BFDBFE"),
	})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A2", "L2", instrStyle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 2, 42); err != nil {
		return err
	}

	sepStyle, err := f.NewStyle(&excelize.Style{
		Fill:   excelize.Fill{Type: "pattern", Color: []string{"#F1F5F9"}, Pattern: 1},
		Border: excelThinBorders("#E2E8F0"),
	})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A3", "L3", sepStyle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 3, 10); err != nil {
		return err
	}

	colSpecs := []struct {
		col    string
		align  string
		numFmt int
	}{
		{"A", "left", 49},
		{"B", "center", 49},
		{"C", "center", 0},
		{"D", "center", 0},
		{"E", "left", 49},
		{"F", "left", 0},
		{"G", "left", 0},
		{"H", "left", 0},
		{"I", "left", 0},
		{"J", "left", 0},
		{"K", "left", 0},
		{"L", "left", 49},
	}

	exampleFills := []string{"#FFFFFF", "#F8FAFC"}
	for r := 4; r <= 9; r++ {
		fill := exampleFills[(r-4)%2]
		if err := f.SetRowHeight(sheet, r, 28); err != nil {
			return err
		}
		for _, spec := range colSpecs {
			st, err := f.NewStyle(&excelize.Style{
				Font:      &excelize.Font{Size: 10, Color: "#334155"},
				Fill:      excelize.Fill{Type: "pattern", Color: []string{fill}, Pattern: 1},
				Alignment: &excelize.Alignment{Horizontal: spec.align, Vertical: "center", WrapText: true},
				Border:    excelThinBorders("#CBD5E1"),
				NumFmt:    spec.numFmt,
			})
			if err != nil {
				return err
			}
			cell := fmt.Sprintf("%s%d", spec.col, r)
			if err := f.SetCellStyle(sheet, cell, cell, st); err != nil {
				return err
			}
		}
	}

	for _, spec := range colSpecs {
		st, err := f.NewStyle(&excelize.Style{
			Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
			Alignment: &excelize.Alignment{Horizontal: spec.align, Vertical: "center", WrapText: true},
			Border:    excelThinBorders("#E2E8F0"),
			NumFmt:    spec.numFmt,
		})
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, spec.col+"10", spec.col+"60", st); err != nil {
			return err
		}
	}
	for r := 10; r <= 60; r++ {
		if err := f.SetRowHeight(sheet, r, 22); err != nil {
			return err
		}
	}

	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      3,
		TopLeftCell: "A4",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{
			{SQRef: "A4", ActiveCell: "A4", Pane: "bottomLeft"},
		},
	}); err != nil {
		return err
	}

	_ = f.AddIgnoredErrors(sheet, "A4:L500", excelize.IgnoredErrorsNumberStoredAsText)

	dvType := excelize.NewDataValidation(true)
	dvType.Sqref = "C4:C500"
	if err := dvType.SetDropList([]string{"pg", "pg_kompleks", "benar_salah", "menjodohkan", "isian", "uraian"}); err != nil {
		return err
	}
	dvType.SetInput("Tipe Soal", "Pilih salah satu dari 6 tipe soal yang didukung sistem.")
	if err := f.AddDataValidation(sheet, dvType); err != nil {
		return err
	}

	dvDiff := excelize.NewDataValidation(true)
	dvDiff.Sqref = "D4:D500"
	if err := dvDiff.SetDropList([]string{"mudah", "sedang", "sulit"}); err != nil {
		return err
	}
	dvDiff.SetInput("Tingkat Kesulitan", "Pilih mudah, sedang, atau sulit.")
	return f.AddDataValidation(sheet, dvDiff)
}

func buildQuestionGuideSheet(f *excelize.File, sheet string, lessons []domain.Lesson, classrooms []domain.Classroom) (string, string, error) {
	if _, err := f.NewSheet(sheet); err != nil {
		return "", "", err
	}

	for col, w := range map[string]float64{"A": 18, "B": 30, "C": 48, "D": 34} {
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return "", "", err
		}
	}

	_ = f.SetSheetRow(sheet, "A1", &[]any{"PANDUAN IMPORT BANK SOAL EXCEL"})
	_ = f.SetSheetRow(sheet, "A2", &[]any{"Isi soal pada sheet 'Format Import Soal' mulai baris ke-4. Baris 1-3 jangan dihapus. Hapus atau ganti 6 baris contoh sebelum upload."})
	_ = f.MergeCell(sheet, "A1", "D1")
	_ = f.MergeCell(sheet, "A2", "D2")

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 13, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1E3A8A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	subtitleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#1E3A8A", Italic: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#EFF6FF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    excelThinBorders("#BFDBFE"),
	})
	subHeaderStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#334155"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#475569"),
	})
	codeStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#1E3A8A"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#CBD5E1"),
	})
	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#1E293B"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border:    excelThinBorders("#CBD5E1"),
	})
	textStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    excelThinBorders("#CBD5E1"),
		NumFmt:    49,
	})
	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "#1E3A8A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})

	_ = f.SetCellStyle(sheet, "A1", "D1", titleStyle)
	_ = f.SetCellStyle(sheet, "A2", "D2", subtitleStyle)
	_ = f.SetRowHeight(sheet, 1, 30)
	_ = f.SetRowHeight(sheet, 2, 26)

	_ = f.SetSheetRow(sheet, "A4", &[]any{"Tipe Soal", "Penggunaan Opsi (option_1..5)", "Format Kolom answer", "Contoh answer"})
	_ = f.SetCellStyle(sheet, "A4", "D4", subHeaderStyle)
	_ = f.SetRowHeight(sheet, 4, 24)

	typeGuides := [][]any{
		{"pg", "Isi minimal option_1 s/d option_2 (maks 5 opsi).", "Nomor indeks opsi benar (1 sampai 5).", "1"},
		{"pg_kompleks", "Isi opsi pilihan (maks 5 opsi).", "Daftar nomor opsi benar dipisah koma.", "1,3"},
		{"benar_salah", "Kosongkan option_1..5.", "Tulis Benar atau Salah.", "Benar"},
		{"menjodohkan", "Kosongkan option_1..5.", "Pasangan 'Premis = Respon' dipisah tanda '|'.", ".docx = Word | .xlsx = Excel"},
		{"isian", "Kosongkan option_1..5.", "Teks jawaban singkat (pisahkan variasi dengan '|').", "bit"},
		{"uraian", "Kosongkan option_1..5.", "Rubrik penilaian / referensi koreksi (opsional).", "Rubrik: RAM volatile, ROM non-volatile"},
	}
	for idx, row := range typeGuides {
		r := 5 + idx
		_ = f.SetSheetRow(sheet, fmt.Sprintf("A%d", r), &row)
		_ = f.SetRowHeight(sheet, r, 26)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), codeStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("D%d", r), bodyStyle)
	}

	_ = f.SetSheetRow(sheet, "A12", &[]any{"REFERENSI MATA PELAJARAN & KELAS TERDAFTAR"})
	_ = f.MergeCell(sheet, "A12", "D12")
	_ = f.SetCellStyle(sheet, "A12", "D12", sectionStyle)
	_ = f.SetRowHeight(sheet, 12, 24)

	_ = f.SetSheetRow(sheet, "A13", &[]any{"No.", "Mata Pelajaran (kolom lesson)", "Kelas (kolom classroom)", "Catatan"})
	_ = f.SetCellStyle(sheet, "A13", "D13", subHeaderStyle)
	_ = f.SetRowHeight(sheet, 13, 22)

	maxRows := len(lessons)
	if len(classrooms) > maxRows {
		maxRows = len(classrooms)
	}
	if maxRows == 0 {
		_ = f.SetSheetRow(sheet, "A14", &[]any{"-", "(Belum ada mapel)", "(Belum ada kelas)", "Tambahkan mapel & kelas di menu master."})
		_ = f.SetCellStyle(sheet, "A14", "D14", bodyStyle)
		_ = f.SetRowHeight(sheet, 14, 22)
		return "", "", nil
	}

	for i := 0; i < maxRows; i++ {
		r := 14 + i
		lessonTitle := ""
		if i < len(lessons) {
			lessonTitle = lessons[i].Title
		}
		classTitle := ""
		if i < len(classrooms) {
			classTitle = classrooms[i].Title
		}
		note := ""
		if i == 0 {
			note = "Kosongkan kolom classroom untuk soal Umum"
		}
		_ = f.SetSheetRow(sheet, fmt.Sprintf("A%d", r), &[]any{i + 1, lessonTitle, classTitle, note})
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), codeStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("C%d", r), textStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("D%d", r), fmt.Sprintf("D%d", r), bodyStyle)
		_ = f.SetRowHeight(sheet, r, 20)
	}

	lessonRef := ""
	if len(lessons) > 0 {
		lessonRef = fmt.Sprintf("'%s'!$B$14:$B$%d", sheet, 13+len(lessons))
	}
	classroomRef := ""
	if len(classrooms) > 0 {
		classroomRef = fmt.Sprintf("'%s'!$C$14:$C$%d", sheet, 13+len(classrooms))
	}
	return lessonRef, classroomRef, nil
}

func (s *QuestionImportService) ImportExcel(ctx context.Context, schoolID int64, r io.Reader, allowedLessonIDs []int64) (*QuestionImportResult, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("file Excel tidak dapat dibaca: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return &QuestionImportResult{Errors: []string{"File Excel tidak memiliki sheet."}}, nil
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("gagal membaca baris sheet: %w", err)
	}

	res := &QuestionImportResult{Errors: []string{}}
	if len(rows) < 4 {
		return res, nil
	}

	colMap := map[string]int{}
	for idx, h := range rows[0] {
		key := strings.ToLower(strings.TrimSpace(h))
		if key != "" {
			colMap[key] = idx
		}
	}

	hasLesson := hasAnyKey(colMap, "lesson", "lesson_id")
	if !hasLesson || !hasAnyKey(colMap, "question") {
		res.Errors = append(res.Errors, "Header Excel wajib memiliki kolom 'lesson' (atau 'lesson_id') dan 'question'.")
		return res, nil
	}

	lessonLookup, classroomLookup, allowedSet, err := s.buildLookups(ctx, schoolID, allowedLessonIDs)
	if err != nil {
		return nil, err
	}

	// Start from row 4 (index 3): row 1 header, row 2 instructions, row 3 separator
	for i := 3; i < len(rows); i++ {
		row := rows[i]
		rowNum := i + 1

		rawQuestion := strings.TrimSpace(getCellByMap(row, colMap, "question"))
		if rawQuestion == "" {
			continue
		}

		rawLesson := strings.TrimSpace(firstNonEmpty(
			getCellByMap(row, colMap, "lesson"),
			getCellByMap(row, colMap, "lesson_id"),
		))
		lessonID, lErr := resolveLesson(rawLesson, lessonLookup, allowedSet)
		if lErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, lErr.Error()))
			continue
		}

		rawClass := strings.TrimSpace(firstNonEmpty(
			getCellByMap(row, colMap, "classroom"),
			getCellByMap(row, colMap, "classroom_id"),
		))
		classroomID, cErr := resolveClassroom(rawClass, classroomLookup)
		if cErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, cErr.Error()))
			continue
		}

		qType := strings.ToLower(strings.TrimSpace(getCellByMap(row, colMap, "type")))
		if qType == "" {
			qType = "pg"
		}

		rawAnswer := getCellByMap(row, colMap, "answer")
		parsedAns, aErr := ParseImportedQuestionAnswer(qType, rawAnswer)
		if aErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, aErr.Error()))
			continue
		}

		diff := normalizeDifficulty(getCellByMap(row, colMap, "difficulty"))
		processedHTML, imgErr := s.storage.ProcessInlineHTMLImages(rawQuestion)
		if imgErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, imgErr.Error()))
			continue
		}

		q := &domain.Question{
			SchoolID:    schoolID,
			LessonID:    &lessonID,
			ClassroomID: classroomID,
			Type:        qType,
			Difficulty:  diff,
			Kompetensi:  strPtrOrNil(getCellByMap(row, colMap, "kompetensi")),
			Question:    processedHTML,
			Option1:     strPtrOrNil(getCellByMap(row, colMap, "option_1")),
			Option2:     strPtrOrNil(getCellByMap(row, colMap, "option_2")),
			Option3:     strPtrOrNil(getCellByMap(row, colMap, "option_3")),
			Option4:     strPtrOrNil(getCellByMap(row, colMap, "option_4")),
			Option5:     strPtrOrNil(getCellByMap(row, colMap, "option_5")),
			Answer:      parsedAns,
		}

		if _, err := s.qRepo.Create(ctx, q); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: gagal menyimpan soal (%v)", rowNum, err))
			continue
		}
		res.Imported++
	}

	return res, nil
}

func (s *QuestionImportService) ImportWord(ctx context.Context, schoolID int64, docxBytes []byte, allowedLessonIDs []int64) (*QuestionImportResult, error) {
	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		return nil, fmt.Errorf("file Word (.docx) tidak valid: %w", err)
	}

	zipFiles := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		zipFiles[f.Name] = f
	}

	docFile, ok := zipFiles["word/document.xml"]
	if !ok {
		return nil, fmt.Errorf("word/document.xml tidak ditemukan di dalam file .docx")
	}

	rels := map[string]string{}
	if relsFile, ok := zipFiles["word/_rels/document.xml.rels"]; ok {
		if rc, err := relsFile.Open(); err == nil {
			if tree, err := parseXMLTree(rc); err == nil {
				for _, rel := range tree.children("Relationship") {
					id := rel.attr("Id")
					target := rel.attr("Target")
					if id != "" && target != "" {
						rels[id] = path.Clean("word/" + strings.TrimPrefix(target, "/"))
					}
				}
			}
			_ = rc.Close()
		}
	}

	rc, err := docFile.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()

	docTree, err := parseXMLTree(rc)
	if err != nil {
		return nil, fmt.Errorf("gagal parse XML dokumen Word: %w", err)
	}

	body := docTree.child("body")
	if body == nil {
		return &QuestionImportResult{Errors: []string{"Isi dokumen Word kosong."}}, nil
	}

	lessonLookup, classroomLookup, allowedSet, err := s.buildLookups(ctx, schoolID, allowedLessonIDs)
	if err != nil {
		return nil, err
	}

	res := &QuestionImportResult{Errors: []string{}}
	expectedCols := map[string]bool{
		"lesson": true, "lesson_id": true, "classroom": true, "classroom_id": true,
		"type": true, "difficulty": true, "kompetensi": true, "question": true,
		"option_1": true, "option_2": true, "option_3": true, "option_4": true,
		"option_5": true, "answer": true,
	}

	for _, tbl := range body.children("tbl") {
		rows := tbl.children("tr")
		if len(rows) <= 1 {
			continue
		}

		headerCells := rows[0].children("tc")
		colMap := map[string]int{}
		for idx, cell := range headerCells {
			h := strings.ToLower(strings.TrimSpace(extractCellText(cell)))
			if expectedCols[h] {
				colMap[h] = idx
			}
		}

		if !hasAnyKey(colMap, "lesson", "lesson_id") || !hasAnyKey(colMap, "question") || !hasAnyKey(colMap, "type") {
			res.Errors = append(res.Errors, "Tabel tidak memiliki kolom wajib (lesson, type, question).")
			break
		}

		for i := 1; i < len(rows); i++ {
			cells := rows[i].children("tc")
			rowNum := i + 1
			rowData := map[string]string{}
			rowImages := map[string]*string{}
			var savedFiles []*string

			for field, colIdx := range colMap {
				if colIdx >= len(cells) {
					continue
				}
				cell := cells[colIdx]
				rowData[field] = strings.TrimSpace(extractCellText(cell))

				if field == "question" || strings.HasPrefix(field, "option_") {
					rID := findFirstImageRelID(cell)
					if rID != "" {
						if zipPath, ok := rels[rID]; ok {
							if zf, ok := zipFiles[zipPath]; ok {
								if imgRC, err := zf.Open(); err == nil {
									imgBytes, _ := io.ReadAll(imgRC)
									_ = imgRC.Close()
									if fname, err := s.storage.StoreQuestionImageBytes(imgBytes); err == nil {
										fn := fname
										rowImages[field] = &fn
										savedFiles = append(savedFiles, &fn)
									}
								}
							}
						}
					}
				}
			}

			rawLesson := firstNonEmpty(rowData["lesson"], rowData["lesson_id"])
			if strings.TrimSpace(rawLesson) == "" || strings.TrimSpace(rowData["question"]) == "" || strings.TrimSpace(rowData["type"]) == "" {
				for _, f := range savedFiles {
					s.storage.DeleteQuestionImage(f)
				}
				continue
			}

			lessonID, lErr := resolveLesson(rawLesson, lessonLookup, allowedSet)
			if lErr != nil {
				for _, f := range savedFiles {
					s.storage.DeleteQuestionImage(f)
				}
				res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, lErr.Error()))
				continue
			}

			classroomID, cErr := resolveClassroom(firstNonEmpty(rowData["classroom"], rowData["classroom_id"]), classroomLookup)
			if cErr != nil {
				for _, f := range savedFiles {
					s.storage.DeleteQuestionImage(f)
				}
				res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, cErr.Error()))
				continue
			}

			qType := strings.ToLower(strings.TrimSpace(rowData["type"]))
			parsedAns, aErr := ParseImportedQuestionAnswer(qType, rowData["answer"])
			if aErr != nil {
				for _, f := range savedFiles {
					s.storage.DeleteQuestionImage(f)
				}
				res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, aErr.Error()))
				continue
			}

			qHTML := "<p>" + strings.ReplaceAll(html.EscapeString(rowData["question"]), "\n", "<br>") + "</p>"
			q := &domain.Question{
				SchoolID:     schoolID,
				LessonID:     &lessonID,
				ClassroomID:  classroomID,
				Type:         qType,
				Difficulty:   normalizeDifficulty(rowData["difficulty"]),
				Kompetensi:   strPtrOrNil(rowData["kompetensi"]),
				Question:     qHTML,
				Image:        rowImages["question"],
				Option1:      strPtrOrNil(rowData["option_1"]),
				Option1Image: rowImages["option_1"],
				Option2:      strPtrOrNil(rowData["option_2"]),
				Option2Image: rowImages["option_2"],
				Option3:      strPtrOrNil(rowData["option_3"]),
				Option3Image: rowImages["option_3"],
				Option4:      strPtrOrNil(rowData["option_4"]),
				Option4Image: rowImages["option_4"],
				Option5:      strPtrOrNil(rowData["option_5"]),
				Option5Image: rowImages["option_5"],
				Answer:       parsedAns,
			}

			if _, err := s.qRepo.Create(ctx, q); err != nil {
				for _, f := range savedFiles {
					s.storage.DeleteQuestionImage(f)
				}
				res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: gagal menyimpan soal (%v)", rowNum, err))
				continue
			}
			res.Imported++
		}
	}

	return res, nil
}

func extractCellText(cell *xmlNode) string {
	var paras []string
	for _, p := range cell.children("p") {
		var line strings.Builder
		for i := range p.Nodes {
			child := &p.Nodes[i]
			switch child.XMLName.Local {
			case "oMathPara":
				line.WriteString(convertOMMLNodeToLaTeX(child))
			case "oMath":
				if latex := convertOMMLNodeToLaTeX(child); latex != "" {
					line.WriteString("$" + latex + "$")
				}
			case "r":
				line.WriteString(extractRunText(child))
			case "hyperlink":
				for _, r := range child.children("r") {
					line.WriteString(extractRunText(r))
				}
			}
		}
		if t := strings.TrimSpace(line.String()); t != "" {
			paras = append(paras, t)
		}
	}
	return strings.Join(paras, "\n")
}

func extractRunText(r *xmlNode) string {
	var b strings.Builder
	for i := range r.Nodes {
		n := &r.Nodes[i]
		switch n.XMLName.Local {
		case "t":
			b.WriteString(n.Content)
		case "tab":
			b.WriteString(" ")
		case "br":
			b.WriteString("\n")
		case "oMath":
			if latex := convertOMMLNodeToLaTeX(n); latex != "" {
				b.WriteString("$" + latex + "$")
			}
		}
	}
	return b.String()
}

func findFirstImageRelID(node *xmlNode) string {
	if node == nil {
		return ""
	}
	if node.XMLName.Local == "blip" {
		if id := node.attr("embed"); id != "" {
			return id
		}
	}
	for i := range node.Nodes {
		if id := findFirstImageRelID(&node.Nodes[i]); id != "" {
			return id
		}
	}
	return ""
}

func (s *QuestionImportService) buildLookups(ctx context.Context, schoolID int64, allowedLessonIDs []int64) (map[string]int64, map[string]int64, map[int64]bool, error) {
	lessons, err := s.masterRepo.ListAllLessons(ctx, schoolID)
	if err != nil {
		return nil, nil, nil, err
	}
	lessonMap := make(map[string]int64, len(lessons)*2)
	for _, l := range lessons {
		lessonMap[strings.ToLower(strings.TrimSpace(l.Title))] = l.ID
		lessonMap[strconv.FormatInt(l.ID, 10)] = l.ID
	}

	classrooms, err := s.masterRepo.ListAllClassrooms(ctx, schoolID)
	if err != nil {
		return nil, nil, nil, err
	}
	classMap := make(map[string]int64, len(classrooms)*2)
	for _, c := range classrooms {
		classMap[strings.ToLower(strings.TrimSpace(c.Title))] = c.ID
		classMap[strconv.FormatInt(c.ID, 10)] = c.ID
	}

	var allowedSet map[int64]bool
	if allowedLessonIDs != nil {
		allowedSet = make(map[int64]bool, len(allowedLessonIDs))
		for _, id := range allowedLessonIDs {
			allowedSet[id] = true
		}
	}
	return lessonMap, classMap, allowedSet, nil
}

func resolveLesson(raw string, lookup map[string]int64, allowed map[int64]bool) (int64, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {
		return 0, fmt.Errorf("mata pelajaran wajib diisi")
	}
	id, ok := lookup[key]
	if !ok {
		return 0, fmt.Errorf("mata pelajaran '%s' tidak ditemukan", raw)
	}
	if allowed != nil && !allowed[id] {
		return 0, fmt.Errorf("anda tidak memiliki akses ke mata pelajaran '%s'", raw)
	}
	return id, nil
}

func resolveClassroom(raw string, lookup map[string]int64) (*int64, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" || key == "umum" || key == "semua" {
		return nil, nil
	}
	id, ok := lookup[key]
	if !ok {
		return nil, fmt.Errorf("kelas '%s' tidak ditemukan", raw)
	}
	return &id, nil
}

func normalizeDifficulty(raw string) *string {
	d := strings.ToLower(strings.TrimSpace(raw))
	switch d {
	case "easy", "mudah":
		v := "mudah"
		return &v
	case "medium", "sedang":
		v := "sedang"
		return &v
	case "hard", "sulit":
		v := "sulit"
		return &v
	default:
		return nil
	}
}

func hasAnyKey(m map[string]int, keys ...string) bool {
	for _, k := range keys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

func getCellByMap(row []string, colMap map[string]int, key string) string {
	idx, ok := colMap[key]
	if !ok {
		return ""
	}
	return getCell(row, idx)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func strPtrOrNil(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}
