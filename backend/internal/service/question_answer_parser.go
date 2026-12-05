package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"cbt-backend/internal/domain"
)

type MatchingPair = domain.MatchingPair

var newlineOrPipeRe = regexp.MustCompile(`\r\n|\r|\n|\|`)

// ParseImportedQuestionAnswer normalizes raw Excel/Word answer text into JSON bytes matching ujian-online.
func ParseImportedQuestionAnswer(qType, rawAnswer string) (json.RawMessage, error) {
	t := strings.ToLower(strings.TrimSpace(qType))
	trimmed := strings.TrimSpace(rawAnswer)

	switch t {
	case "pg":
		if trimmed == "" {
			return nil, fmt.Errorf("jawaban soal PG harus diisi angka 1-5")
		}
		if strings.Contains(trimmed, ",") {
			return nil, fmt.Errorf("soal PG hanya boleh memiliki 1 jawaban benar (angka 1-5)")
		}
		num, err := strconv.Atoi(trimmed)
		if err != nil || num < 1 || num > 5 {
			return nil, fmt.Errorf("jawaban soal PG '%s' tidak valid (gunakan angka 1-5)", trimmed)
		}
		b, _ := json.Marshal([]string{strconv.Itoa(num)})
		return b, nil

	case "pg_kompleks":
		parts := strings.Split(trimmed, ",")
		seen := map[string]bool{}
		selected := make([]string, 0)
		for _, p := range parts {
			item := strings.TrimSpace(p)
			if item == "" {
				continue
			}
			num, err := strconv.Atoi(item)
			if err != nil || num < 1 || num > 5 {
				return nil, fmt.Errorf("jawaban PG Kompleks '%s' tidak valid (gunakan angka 1-5 dipisah koma)", item)
			}
			val := strconv.Itoa(num)
			if !seen[val] {
				seen[val] = true
				selected = append(selected, val)
			}
		}
		if len(selected) == 0 {
			return nil, fmt.Errorf("jawaban PG Kompleks minimal berisi 1 pilihan (1-5)")
		}
		b, _ := json.Marshal(selected)
		return b, nil

	case "benar_salah":
		lower := strings.ToLower(trimmed)
		switch lower {
		case "benar", "b", "true", "t", "1", "ya":
			b, _ := json.Marshal([]string{"benar"})
			return b, nil
		case "salah", "s", "false", "f", "2", "0", "tidak":
			b, _ := json.Marshal([]string{"salah"})
			return b, nil
		default:
			return nil, fmt.Errorf("jawaban Benar/Salah '%s' tidak valid (gunakan Benar/Salah atau B/S)", rawAnswer)
		}

	case "menjodohkan":
		if trimmed == "" {
			return nil, fmt.Errorf("jawaban menjodohkan tidak boleh kosong (format: Premis = Respon | ...)")
		}
		chunks := newlineOrPipeRe.Split(trimmed, -1)
		pairs := make([]MatchingPair, 0)
		for _, ch := range chunks {
			line := strings.TrimSpace(ch)
			if line == "" {
				continue
			}
			idx := strings.Index(line, "=")
			if idx < 0 {
				return nil, fmt.Errorf("format menjodohkan tidak valid pada '%s' (gunakan '=')", line)
			}
			premis := strings.TrimSpace(line[:idx])
			respon := strings.TrimSpace(line[idx+1:])
			if premis == "" || respon == "" {
				return nil, fmt.Errorf("pasangan menjodohkan pada '%s' tidak lengkap", line)
			}
			pairs = append(pairs, MatchingPair{Premis: premis, Respon: respon})
		}
		if len(pairs) < 2 {
			return nil, fmt.Errorf("soal menjodohkan minimal memiliki 2 pasangan (Premis = Respon)")
		}
		b, _ := json.Marshal(pairs)
		return b, nil

	case "isian":
		if trimmed == "" {
			return nil, fmt.Errorf("kunci jawaban soal isian tidak boleh kosong")
		}
		b, _ := json.Marshal([]string{trimmed})
		return b, nil

	case "uraian":
		if trimmed == "" {
			return json.RawMessage(`[]`), nil
		}
		b, _ := json.Marshal([]string{trimmed})
		return b, nil

	default:
		return nil, fmt.Errorf("tipe soal '%s' tidak valid", qType)
	}
}
