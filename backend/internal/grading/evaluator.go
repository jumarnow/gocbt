package grading

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"cbt-backend/internal/domain"
)

var typeOrder = []string{"pg", "pg_kompleks", "benar_salah", "menjodohkan", "isian", "uraian"}

var typeLabels = map[string]string{
	"pg":          "Pilihan Ganda",
	"pg_kompleks": "PG Kompleks",
	"benar_salah": "Benar / Salah",
	"menjodohkan": "Menjodohkan",
	"isian":       "Isian",
	"uraian":      "Uraian",
}

func IsAutomaticallyGradable(qType string) bool {
	switch qType {
	case "pg", "pg_kompleks", "benar_salah", "menjodohkan", "isian":
		return true
	default:
		return false
	}
}

// NormalizeJSONValue unwraps up to 3 layers of JSON-encoded strings (handles legacy double-encoded answers).
func NormalizeJSONValue(raw any) any {
	cur := raw
	for i := 0; i < 3; i++ {
		str, ok := cur.(string)
		if !ok {
			if rawBytes, isBytes := cur.(json.RawMessage); isBytes {
				str = strings.TrimSpace(string(rawBytes))
				if str == "" {
					return ""
				}
				var decoded any
				if err := json.Unmarshal([]byte(str), &decoded); err != nil {
					return str
				}
				cur = decoded
				continue
			}
			break
		}
		trimmed := strings.TrimSpace(str)
		if trimmed == "" {
			return ""
		}
		var decoded any
		if err := json.Unmarshal([]byte(trimmed), &decoded); err != nil {
			break
		}
		cur = decoded
	}
	return cur
}

func EvaluateAnswer(qType string, correctAnswerRaw json.RawMessage, studentAnswerRaw any) string {
	if IsAnswerCorrect(qType, correctAnswerRaw, studentAnswerRaw) {
		return "Y"
	}
	return "N"
}

func IsAnswerCorrect(qType string, correctAnswerRaw json.RawMessage, studentAnswerRaw any) bool {
	correct := NormalizeJSONValue(correctAnswerRaw)
	student := NormalizeJSONValue(studentAnswerRaw)

	switch qType {
	case "pg":
		c, ok1 := normalizeScalar(correct)
		s, ok2 := normalizeScalar(student)
		return ok1 && ok2 && c == s

	case "benar_salah":
		c, ok1 := normalizeTrueFalse(correct)
		s, ok2 := normalizeTrueFalse(student)
		return ok1 && ok2 && c == s

	case "pg_kompleks":
		cSet := normalizeOptionSet(correct)
		sSet := normalizeOptionSet(student)
		if len(cSet) == 0 || len(cSet) != len(sSet) {
			return false
		}
		for i := range cSet {
			if cSet[i] != sSet[i] {
				return false
			}
		}
		return true

	case "menjodohkan":
		cPairs := normalizeMatchingPairs(correct)
		sPairs := normalizeMatchingPairs(student)
		if len(cPairs) == 0 || len(cPairs) != len(sPairs) {
			return false
		}
		for i := range cPairs {
			if cPairs[i].Premis != sPairs[i].Premis || cPairs[i].Respon != sPairs[i].Respon {
				return false
			}
		}
		return true

	case "isian":
		sText := normalizeIsianText(student)
		if sText == "" {
			return false
		}
		candidates := normalizeIsianCandidates(correct)
		for _, c := range candidates {
			if c != "" && c == sText {
				return true
			}
		}
		if joined := strings.Join(candidates, " "); joined != "" && joined == sText {
			return true
		}
		return false

	default:
		return false
	}
}

func CalculateGradeSummaryWithBreakdown(weights domain.QuestionWeights, answers []domain.Answer) domain.GradeSummary {
	if len(weights) == 0 {
		weights = map[string]float64{
			"pg": 15, "pg_kompleks": 20, "benar_salah": 10,
			"menjodohkan": 15, "isian": 15, "uraian": 25,
		}
	}

	grouped := make(map[string][]domain.Answer)
	for _, ans := range answers {
		t := "pg"
		if ans.Question != nil && ans.Question.Type != "" {
			t = ans.Question.Type
		}
		grouped[t] = append(grouped[t], ans)
	}

	var totalWeighted float64
	totalCorrect := 0
	breakdown := make([]domain.TypeBreakdownItem, 0)

	for _, t := range typeOrder {
		items, exists := grouped[t]
		if !exists || len(items) == 0 {
			continue
		}

		countOfType := len(items)
		weight := weights[t]
		var sumScore float64
		typeCorrect := 0
		typeGraded := 0
		isManual := t == "isian" || t == "uraian"

		for _, ans := range items {
			if isManual {
				if ans.IsGraded == "Y" && ans.ManualScore != nil {
					sumScore += *ans.ManualScore
					typeGraded++
				} else if t == "isian" && ans.IsCorrect == "Y" {
					sumScore += 100
				}
				if ans.IsCorrect == "Y" {
					typeCorrect++
				}
			} else {
				typeGraded++
				if ans.IsCorrect == "Y" {
					sumScore += 100
					typeCorrect++
				}
			}
		}

		avgScore := sumScore / float64(countOfType)
		var weightedScore float64
		if weight > 0 {
			weightedScore = avgScore * (weight / 100.0)
			totalWeighted += weightedScore
			totalCorrect += typeCorrect
		}

		pending := 0
		if isManual && countOfType > typeGraded {
			pending = countOfType - typeGraded
		}

		breakdown = append(breakdown, domain.TypeBreakdownItem{
			Type:           t,
			Label:          typeLabels[t],
			TotalQuestions: countOfType,
			CorrectCount:   typeCorrect,
			GradedCount:    typeGraded,
			PendingCount:   pending,
			IsManual:       isManual,
			Weight:         round2(weight),
			AvgScore:       round2(avgScore),
			WeightedScore:  round2(weightedScore),
		})
	}

	return domain.GradeSummary{
		TotalCorrect: totalCorrect,
		Grade:        round2(totalWeighted),
		Breakdown:    breakdown,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func normalizeScalar(val any) (string, bool) {
	val = NormalizeJSONValue(val)
	if arr, ok := val.([]any); ok {
		if len(arr) == 0 {
			return "", false
		}
		val = arr[0]
	}
	if val == nil {
		return "", false
	}
	s := strings.TrimSpace(anyToString(val))
	if s == "" {
		return "", false
	}
	return s, true
}

func normalizeOptionSet(val any) []string {
	val = NormalizeJSONValue(val)
	var rawItems []any
	if arr, ok := val.([]any); ok {
		rawItems = arr
	} else if s, ok := normalizeScalar(val); ok {
		return []string{s}
	} else {
		return nil
	}

	out := make([]string, 0, len(rawItems))
	for _, it := range rawItems {
		if s, ok := normalizeScalar(it); ok {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func normalizeMatchingPairs(val any) []domain.MatchingPair {
	val = NormalizeJSONValue(val)
	arr, ok := val.([]any)
	if !ok {
		return nil
	}
	pairs := make([]domain.MatchingPair, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		premis := strings.TrimSpace(anyToString(m["premis"]))
		respon := strings.TrimSpace(anyToString(m["respon"]))
		if premis == "" && respon == "" {
			continue
		}
		pairs = append(pairs, domain.MatchingPair{Premis: premis, Respon: respon})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Premis != pairs[j].Premis {
			return pairs[i].Premis < pairs[j].Premis
		}
		return pairs[i].Respon < pairs[j].Respon
	})
	return pairs
}

func normalizeTrueFalse(val any) (string, bool) {
	s, ok := normalizeScalar(val)
	if !ok {
		return "", false
	}
	switch strings.ToLower(s) {
	case "benar", "b", "true", "t", "1", "ya":
		return "benar", true
	case "salah", "s", "false", "f", "2", "0", "tidak":
		return "salah", true
	default:
		return "", false
	}
}

func normalizeIsianText(val any) string {
	val = NormalizeJSONValue(val)
	if arr, ok := val.([]any); ok {
		parts := make([]string, 0, len(arr))
		for _, it := range arr {
			parts = append(parts, strings.TrimSpace(anyToString(it)))
		}
		return strings.ToLower(strings.TrimSpace(strings.Join(parts, " ")))
	}
	return strings.ToLower(strings.TrimSpace(anyToString(val)))
}

func normalizeIsianCandidates(val any) []string {
	val = NormalizeJSONValue(val)
	if arr, ok := val.([]any); ok {
		out := make([]string, 0, len(arr))
		for _, it := range arr {
			if s := strings.ToLower(strings.TrimSpace(anyToString(it))); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	if s := strings.ToLower(strings.TrimSpace(anyToString(val))); s != "" {
		return []string{s}
	}
	return nil
}

func anyToString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if x == math.Trunc(x) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func SerializeSubmittedAnswer(val any) string {
	if IsEmptySubmittedAnswer(val) {
		return ""
	}
	switch x := val.(type) {
	case string:
		return strings.TrimSpace(x)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

func IsEmptySubmittedAnswer(val any) bool {
	if val == nil {
		return true
	}
	switch x := val.(type) {
	case string:
		t := strings.TrimSpace(x)
		return t == "" || t == "0"
	case float64:
		return x == 0
	case int:
		return x == 0
	case []any:
		for _, item := range x {
			if !IsEmptySubmittedAnswer(item) {
				return false
			}
		}
		return true
	case map[string]any:
		return len(x) == 0
	default:
		return false
	}
}
