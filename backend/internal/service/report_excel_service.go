package service

import (
	"bytes"
	"time"

	"github.com/xuri/excelize/v2"
)

type GradeExportRow struct {
	StudentName  string
	SessionTitle string
	Classroom    string
	LessonTitle  string
	TotalCorrect int
	Grade        float64
}

func GenerateGradesReportExcel(examTitle string, rows []GradeExportRow, loc *time.Location) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Laporan Nilai"
	_ = f.SetSheetName(f.GetSheetName(0), sheet)

	nowStr := time.Now().In(loc).Format("02 Jan 2006, 15:04") + " WIB"

	_ = f.SetSheetRow(sheet, "A1", &[]any{"LAPORAN NILAI UJIAN"})
	_ = f.SetSheetRow(sheet, "A2", &[]any{"Ujian: " + examTitle})
	_ = f.SetSheetRow(sheet, "A3", &[]any{"Dicetak: " + nowStr})
	_ = f.SetSheetRow(sheet, "A4", &[]any{
		"No.", "Nama Siswa", "Sesi", "Ruangan / Kelas", "Mata Pelajaran", "Jumlah Benar", "Nilai Akhir", "Keterangan",
	})

	_ = f.MergeCell(sheet, "A1", "H1")
	_ = f.MergeCell(sheet, "A2", "H2")
	_ = f.MergeCell(sheet, "A3", "H3")

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "#1E3A5F"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	_ = f.SetCellStyle(sheet, "A1", "H1", titleStyle)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1E3A8A"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	_ = f.SetCellStyle(sheet, "A4", "H4", headerStyle)

	for idx, r := range rows {
		ket := "Kurang"
		if r.Grade >= 80 {
			ket = "Sangat Baik"
		} else if r.Grade >= 70 {
			ket = "Baik"
		} else if r.Grade >= 60 {
			ket = "Cukup"
		}
		rowIdx := idx + 5
		cell, _ := excelize.CoordinatesToCellName(1, rowIdx)
		_ = f.SetSheetRow(sheet, cell, &[]any{
			idx + 1,
			r.StudentName,
			r.SessionTitle,
			r.Classroom,
			r.LessonTitle,
			r.TotalCorrect,
			r.Grade,
			ket,
		})
	}

	colWidths := map[string]float64{
		"A": 6, "B": 28, "C": 22, "D": 20, "E": 22, "F": 14, "G": 14, "H": 16,
	}
	for col, w := range colWidths {
		_ = f.SetColWidth(sheet, col, col, w)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
