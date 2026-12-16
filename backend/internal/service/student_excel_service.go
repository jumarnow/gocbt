package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
	"github.com/xuri/excelize/v2"
)

type StudentExcelService struct {
	masterRepo *repository.MasterRepository
	subSvc     *SubscriptionService
}

func NewStudentExcelService(masterRepo *repository.MasterRepository, subSvc *SubscriptionService) *StudentExcelService {
	return &StudentExcelService{
		masterRepo: masterRepo,
		subSvc:     subSvc,
	}
}

type StudentImportResult struct {
	RowsImported int      `json:"rows_imported"`
	SkippedLimit int      `json:"skipped_limit"`
	Errors       []string `json:"errors"`
}

const (
	studentDataSheetName  = "Data Siswa"
	studentGuideSheetName = "Panduan dan Kelas"
)

func (s *StudentExcelService) GenerateFormat(ctx context.Context, schoolID int64) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := studentDataSheetName
	if err := f.SetSheetName(f.GetSheetName(0), sheet); err != nil {
		return nil, err
	}

	classroomTitle := s.masterRepo.GetFirstClassroomTitle(ctx, schoolID)
	classrooms, err := s.masterRepo.ListAllClassrooms(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	if err := buildStudentDataSheet(f, sheet, classroomTitle); err != nil {
		return nil, err
	}

	classroomRef, err := buildStudentGuideSheet(f, studentGuideSheetName, classrooms)
	if err != nil {
		return nil, err
	}
	if classroomRef != "" {
		dvClass := excelize.NewDataValidation(true)
		dvClass.Sqref = "E2:E500"
		dvClass.SetSqrefDropList(classroomRef)
		dvClass.SetInput("Kelas", "Pilih nama kelas yang terdaftar pada sheet Panduan dan Kelas.")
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

func excelThinBorders(color string) []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: color, Style: 1},
		{Type: "right", Color: color, Style: 1},
		{Type: "top", Color: color, Style: 1},
		{Type: "bottom", Color: color, Style: 1},
	}
}

func buildStudentDataSheet(f *excelize.File, sheet, classroomTitle string) error {
	rows := [][]any{
		{"nisn", "name", "password", "gender", "classroom"},
		{"1234567890", "Contoh Siswa", "password123", "L", classroomTitle},
		{"1234567891", "Contoh Siswi", "password123", "P", classroomTitle},
	}
	for idx, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, idx+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return err
		}
	}

	colWidths := map[string]float64{
		"A": 20,
		"B": 32,
		"C": 20,
		"D": 12,
		"E": 22,
	}
	for col, w := range colWidths {
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return err
		}
	}

	// Preserve leading zeros when users type NISN/password/numeric classroom names
	textColStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return err
	}
	for _, col := range []string{"A", "C", "E"} {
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
	if err := f.SetCellStyle(sheet, "A1", "E1", headerStyle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheet, 1, 30); err != nil {
		return err
	}

	newExampleStyle := func(fillColor, align string, textNumFmt int) (int, error) {
		return f.NewStyle(&excelize.Style{
			Font:      &excelize.Font{Size: 10, Color: "#334155", Italic: true},
			Fill:      excelize.Fill{Type: "pattern", Color: []string{fillColor}, Pattern: 1},
			Alignment: &excelize.Alignment{Horizontal: align, Vertical: "center"},
			Border:    excelThinBorders("#CBD5E1"),
			NumFmt:    textNumFmt,
		})
	}
	newDataStyle := func(align string, textNumFmt int) (int, error) {
		return f.NewStyle(&excelize.Style{
			Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
			Alignment: &excelize.Alignment{Horizontal: align, Vertical: "center"},
			Border:    excelThinBorders("#E2E8F0"),
			NumFmt:    textNumFmt,
		})
	}

	colSpecs := []struct {
		col    string
		align  string
		numFmt int
	}{
		{"A", "center", 49},
		{"B", "left", 0},
		{"C", "left", 49},
		{"D", "center", 0},
		{"E", "center", 49},
	}

	exampleFills := []string{"#EFF6FF", "#F8FAFC"}
	for idx, fill := range exampleFills {
		rowNum := idx + 2
		if err := f.SetRowHeight(sheet, rowNum, 22); err != nil {
			return err
		}
		for _, spec := range colSpecs {
			st, err := newExampleStyle(fill, spec.align, spec.numFmt)
			if err != nil {
				return err
			}
			cell := fmt.Sprintf("%s%d", spec.col, rowNum)
			if err := f.SetCellStyle(sheet, cell, cell, st); err != nil {
				return err
			}
		}
	}

	for _, spec := range colSpecs {
		st, err := newDataStyle(spec.align, spec.numFmt)
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet, spec.col+"4", spec.col+"50", st); err != nil {
			return err
		}
	}
	for r := 4; r <= 50; r++ {
		if err := f.SetRowHeight(sheet, r, 21); err != nil {
			return err
		}
	}

	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{
			{SQRef: "A2", ActiveCell: "A2", Pane: "bottomLeft"},
		},
	}); err != nil {
		return err
	}

	_ = f.AddIgnoredErrors(sheet, "A2:E500", excelize.IgnoredErrorsNumberStoredAsText)

	dvGender := excelize.NewDataValidation(true)
	dvGender.Sqref = "D2:D500"
	if err := dvGender.SetDropList([]string{"L", "P"}); err != nil {
		return err
	}
	dvGender.SetInput("Jenis Kelamin", "Pilih L (Laki-laki) atau P (Perempuan).")
	dvGender.SetError(excelize.DataValidationErrorStyleStop, "Input Tidak Valid", "Gunakan L untuk Laki-laki atau P untuk Perempuan.")
	return f.AddDataValidation(sheet, dvGender)
}

func buildStudentGuideSheet(f *excelize.File, sheet string, classrooms []domain.Classroom) (string, error) {
	if _, err := f.NewSheet(sheet); err != nil {
		return "", err
	}

	colWidths := map[string]float64{
		"A": 16,
		"B": 28,
		"C": 56,
		"D": 24,
	}
	for col, w := range colWidths {
		if err := f.SetColWidth(sheet, col, col, w); err != nil {
			return "", err
		}
	}

	_ = f.SetSheetRow(sheet, "A1", &[]any{"PANDUAN IMPORT DATA PESERTA UJIAN"})
	_ = f.SetSheetRow(sheet, "A2", &[]any{"Isi data siswa pada sheet 'Data Siswa' mulai baris ke-2. Hapus atau timpa 2 baris contoh sebelum upload."})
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
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#BFDBFE"),
	})
	_ = f.SetCellStyle(sheet, "A1", "D1", titleStyle)
	_ = f.SetCellStyle(sheet, "A2", "D2", subtitleStyle)
	_ = f.SetRowHeight(sheet, 1, 30)
	_ = f.SetRowHeight(sheet, 2, 24)

	subHeaderStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#334155"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#475569"),
	})
	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#1E293B"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border:    excelThinBorders("#CBD5E1"),
	})
	codeCellStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#1E3A8A"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#CBD5E1"),
	})

	_ = f.SetSheetRow(sheet, "A4", &[]any{"Kolom", "Keterangan", "Aturan / Format Pengisian", "Contoh"})
	_ = f.SetCellStyle(sheet, "A4", "D4", subHeaderStyle)
	_ = f.SetRowHeight(sheet, 4, 24)

	guideRows := [][]any{
		{"nisn", "Wajib & Unik", "Nomor Induk Siswa Nasional (digunakan untuk login peserta). Disimpan sebagai teks agar angka 0 di depan tidak hilang.", "0091234567"},
		{"name", "Wajib", "Nama lengkap peserta ujian.", "Ahmad Fauzan"},
		{"password", "Wajib", "Kata sandi awal peserta untuk login ujian.", "password123"},
		{"gender", "Wajib (L / P)", "Jenis kelamin peserta: isi tepat 'L' (Laki-laki) atau 'P' (Perempuan).", "L"},
		{"classroom", "Wajib", "Nama kelas harus persis sama dengan nama kelas yang terdaftar pada daftar di bawah.", "X IPA 1"},
	}
	for idx, row := range guideRows {
		r := idx + 5
		_ = f.SetSheetRow(sheet, fmt.Sprintf("A%d", r), &row)
		_ = f.SetRowHeight(sheet, r, 26)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), codeCellStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("D%d", r), bodyStyle)
	}

	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "#1E3A8A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	_ = f.SetSheetRow(sheet, "A11", &[]any{"DAFTAR KELAS TERDAFTAR DI SISTEM"})
	_ = f.MergeCell(sheet, "A11", "B11")
	_ = f.SetCellStyle(sheet, "A11", "B11", sectionStyle)
	_ = f.SetRowHeight(sheet, 11, 24)

	_ = f.SetSheetRow(sheet, "A12", &[]any{"No.", "Nama Kelas (untuk kolom classroom)"})
	_ = f.SetCellStyle(sheet, "A12", "B12", subHeaderStyle)
	_ = f.SetRowHeight(sheet, 12, 22)

	if len(classrooms) == 0 {
		_ = f.SetSheetRow(sheet, "A13", &[]any{"-", "Belum ada kelas terdaftar. Tambahkan terlebih dahulu di menu Kelas."})
		_ = f.SetCellStyle(sheet, "A13", "B13", bodyStyle)
		_ = f.SetRowHeight(sheet, 13, 22)
		return "", nil
	}

	centerBodyStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#1E293B"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    excelThinBorders("#CBD5E1"),
	})
	textBodyStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "#0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    excelThinBorders("#CBD5E1"),
		NumFmt:    49,
	})

	for idx, cl := range classrooms {
		r := 13 + idx
		_ = f.SetSheetRow(sheet, fmt.Sprintf("A%d", r), &[]any{idx + 1, cl.Title})
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), centerBodyStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), textBodyStyle)
		_ = f.SetRowHeight(sheet, r, 20)
	}

	return fmt.Sprintf("'%s'!$B$13:$B$%d", sheet, 12+len(classrooms)), nil
}

func (s *StudentExcelService) Import(ctx context.Context, schoolID int64, r io.Reader) (*StudentImportResult, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("file Excel tidak dapat dibaca: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return &StudentImportResult{Errors: []string{"File Excel tidak memiliki sheet."}}, nil
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("gagal membaca baris sheet: %w", err)
	}

	res := &StudentImportResult{
		Errors: []string{},
	}
	if len(rows) <= 1 {
		return res, nil
	}

	colIndex := map[string]int{}
	for idx, h := range rows[0] {
		key := strings.ToLower(strings.TrimSpace(h))
		if key != "" {
			colIndex[key] = idx
		}
	}

	requiredCols := []string{"nisn", "name", "password", "gender", "classroom"}
	for _, col := range requiredCols {
		if _, ok := colIndex[col]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("Header kolom '%s' tidak ditemukan pada baris 1.", col))
			return res, nil
		}
	}

	remainingQuota := s.subSvc.GetRemainingStudentQuotaForSchool(ctx, schoolID)

	// Preload classrooms for O(1) lookup by lowercase title
	allClassrooms, err := s.masterRepo.ListAllClassrooms(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	classroomByTitle := make(map[string]int64, len(allClassrooms))
	for _, cl := range allClassrooms {
		classroomByTitle[strings.ToLower(strings.TrimSpace(cl.Title))] = cl.ID
	}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		rowNum := i + 1

		nisn := normalizeNISNCell(getCell(row, colIndex["nisn"]))
		name := strings.TrimSpace(getCell(row, colIndex["name"]))
		password := strings.TrimSpace(getCell(row, colIndex["password"]))
		gender := strings.ToUpper(strings.TrimSpace(getCell(row, colIndex["gender"])))
		classroomTitle := strings.TrimSpace(getCell(row, colIndex["classroom"]))

		if nisn == "" && name == "" && password == "" && gender == "" && classroomTitle == "" {
			continue
		}

		if remainingQuota != nil && int64(res.RowsImported) >= *remainingQuota {
			res.SkippedLimit++
			continue
		}

		var rowErrs []string
		if nisn == "" {
			rowErrs = append(rowErrs, "NISN wajib diisi.")
		}
		if name == "" {
			rowErrs = append(rowErrs, "Nama siswa wajib diisi.")
		}
		if password == "" {
			rowErrs = append(rowErrs, "Password wajib diisi.")
		}
		if gender != "L" && gender != "P" {
			rowErrs = append(rowErrs, "Gender harus 'L' atau 'P'.")
		}

		classroomID, ok := classroomByTitle[strings.ToLower(classroomTitle)]
		if classroomTitle == "" || !ok {
			rowErrs = append(rowErrs, fmt.Sprintf("Kelas '%s' tidak ditemukan.", classroomTitle))
		}

		if nisn != "" {
			exists, err := s.masterRepo.StudentNISNExists(ctx, nisn, 0)
			if err != nil {
				return nil, err
			}
			if exists {
				rowErrs = append(rowErrs, fmt.Sprintf("NISN '%s' sudah terdaftar di sistem.", nisn))
			}
		}

		if len(rowErrs) > 0 {
			for _, re := range rowErrs {
				res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: %s", rowNum, re))
			}
			continue
		}

		if _, err := s.masterRepo.CreateStudent(ctx, schoolID, classroomID, nisn, name, password, gender); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: gagal menyimpan data (%v)", rowNum, err))
			continue
		}

		res.RowsImported++
	}

	s.subSvc.ClearStudentCountCacheForSchool(schoolID)
	return res, nil
}

func getCell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return row[idx]
}

func normalizeNISNCell(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	// Handle scientific notation from Excel numeric formatting (e.g. 1.23456789E+9)
	if strings.ContainsAny(trimmed, "eE") {
		if f, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return strconv.FormatFloat(math.Round(f), 'f', 0, 64)
		}
	}
	if strings.HasSuffix(trimmed, ".0") {
		candidate := strings.TrimSuffix(trimmed, ".0")
		if _, err := strconv.ParseInt(candidate, 10, 64); err == nil {
			return candidate
		}
	}
	return trimmed
}
