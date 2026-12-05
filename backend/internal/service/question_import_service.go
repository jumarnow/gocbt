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

func (s *QuestionImportService) GenerateExcelFormat() ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Format Import Soal"
	_ = f.SetSheetName(f.GetSheetName(0), sheet)

	rows := [][]any{
		{"lesson", "classroom", "type", "difficulty", "kompetensi", "question", "option_1", "option_2", "option_3", "option_4", "option_5", "answer"},
		{
			"Nama Mata Pelajaran (misal: Matematika) atau ID Mapel",
			"Nama Kelas (misal: X IPA 1) atau ID Kelas, kosongkan jika Umum",
			"pg / pg_kompleks / benar_salah / menjodohkan / isian / uraian",
			"mudah / sedang / sulit",
			"Kompetensi Dasar (opsional)",
			"Teks soal lengkap",
			"Teks pilihan A",
			"Teks pilihan B",
			"Teks pilihan C",
			"Teks pilihan D",
			"Teks pilihan E (opsional)",
			"Jawaban benar (1-5, 1,3,5, Benar/Salah, teks essay, atau Premis = Respon | ...)",
		},
		{"", "", "", "", "", "", "", "", "", "", "", ""},
		{"Informatika", "", "pg", "mudah", "KD 3.1", "Komponen otak utama komputer adalah...", "CPU", "RAM", "HDD", "PSU", "", "1"},
		{"Informatika", "", "pg_kompleks", "sedang", "KD 3.2", "Manakah perangkat input komputer?", "Keyboard", "Monitor", "Mouse", "Speaker", "", "1,3"},
		{"Informatika", "", "benar_salah", "mudah", "KD 3.3", "RAM bersifat volatile (hilang saat listrik mati).", "", "", "", "", "", "Benar"},
		{"Informatika", "", "menjodohkan", "sedang", "KD 3.4", "Jodohkan ekstensi berkas dengan aplikasinya!", "", "", "", "", "", ".docx = Word | .xlsx = Excel | .pptx = PowerPoint"},
		{"Informatika", "", "isian", "mudah", "KD 3.5", "Satuan data terkecil bernilai 0 atau 1 disebut...", "", "", "", "", "", "bit"},
		{"Informatika", "", "uraian", "sulit", "KD 4.1", "Jelaskan perbedaan RAM dan ROM!", "", "", "", "", "", "Rubrik: RAM volatile, ROM non-volatile"},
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

func (s *QuestionImportService) ImportExcel(ctx context.Context, r io.Reader, allowedLessonIDs []int64) (*QuestionImportResult, error) {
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

	lessonLookup, classroomLookup, allowedSet, err := s.buildLookups(ctx, allowedLessonIDs)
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

func (s *QuestionImportService) ImportWord(ctx context.Context, docxBytes []byte, allowedLessonIDs []int64) (*QuestionImportResult, error) {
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

	lessonLookup, classroomLookup, allowedSet, err := s.buildLookups(ctx, allowedLessonIDs)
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

func (s *QuestionImportService) buildLookups(ctx context.Context, allowedLessonIDs []int64) (map[string]int64, map[string]int64, map[int64]bool, error) {
	lessons, err := s.masterRepo.ListAllLessons(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	lessonMap := make(map[string]int64, len(lessons)*2)
	for _, l := range lessons {
		lessonMap[strings.ToLower(strings.TrimSpace(l.Title))] = l.ID
		lessonMap[strconv.FormatInt(l.ID, 10)] = l.ID
	}

	classrooms, err := s.masterRepo.ListAllClassrooms(ctx)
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
