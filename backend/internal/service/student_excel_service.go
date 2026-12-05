package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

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

func (s *StudentExcelService) GenerateFormat(ctx context.Context) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	classroomTitle := s.masterRepo.GetFirstClassroomTitle(ctx)

	rows := [][]any{
		{"nisn", "name", "password", "gender", "classroom"},
		{"1234567890", "Contoh Siswa", "password123", "L", classroomTitle},
		{"1234567891", "Contoh Siswi", "password123", "P", classroomTitle},
	}

	for idx, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, idx+1)
		if err := f.SetSheetRow(sheet, cell, &row); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *StudentExcelService) Import(ctx context.Context, r io.Reader) (*StudentImportResult, error) {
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

	remainingQuota := s.subSvc.GetRemainingStudentQuota(ctx)

	// Preload classrooms for O(1) lookup by lowercase title
	allClassrooms, err := s.masterRepo.ListAllClassrooms(ctx)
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

		if _, err := s.masterRepo.CreateStudent(ctx, classroomID, nisn, name, password, gender); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("Baris %d: gagal menyimpan data (%v)", rowNum, err))
			continue
		}

		res.RowsImported++
	}

	s.subSvc.ClearStudentCountCache()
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
