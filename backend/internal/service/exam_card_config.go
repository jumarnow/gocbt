package service

import (
	"encoding/base64"
	"encoding/json"

	qrcode "github.com/skip2/go-qrcode"
)

type ExamCardConfig struct {
	Layout  map[string]any `json:"layout"`
	Design  map[string]any `json:"design"`
	Header  map[string]any `json:"header"`
	Fields  map[string]any `json:"fields"`
	Extras  map[string]any `json:"extras"`
}

func ExamCardMetadata() map[string]any {
	return map[string]any{
		"paper_sizes": map[string]any{
			"A4":     map[string]any{"label": "A4 (210 × 297 mm)", "width_mm": 210.0, "height_mm": 297.0},
			"F4":     map[string]any{"label": "F4 / Folio (215 × 330 mm)", "width_mm": 215.0, "height_mm": 330.0},
			"Letter": map[string]any{"label": "Letter (215.9 × 279.4 mm)", "width_mm": 215.9, "height_mm": 279.4},
			"Legal":  map[string]any{"label": "Legal (215.9 × 355.6 mm)", "width_mm": 215.9, "height_mm": 355.6},
		},
		"card_presets": map[string]any{
			"custom":  map[string]any{"label": "Kustom (Manual mm)", "width_mm": 90.0, "height_mm": 0.0},
			"id_card": map[string]any{"label": "ID Card / KTP (85.6 × 54 mm)", "width_mm": 85.6, "height_mm": 54.0},
			"medium":  map[string]any{"label": "Sedang (90 × 62 mm)", "width_mm": 90.0, "height_mm": 62.0},
			"large":   map[string]any{"label": "Besar (95 × 125 mm)", "width_mm": 95.0, "height_mm": 125.0},
		},
		"font_families": map[string]any{
			"arial":     map[string]any{"label": "Sans Serif (Arial)", "css": "Arial, Helvetica, sans-serif"},
			"quicksand": map[string]any{"label": "Modern (Quicksand)", "css": "'Quicksand', Arial, sans-serif"},
			"times":     map[string]any{"label": "Serif Resmi (Times)", "css": "'Times New Roman', Georgia, serif"},
			"courier":   map[string]any{"label": "Monospace (Courier)", "css": "'Courier New', monospace"},
		},
		"themes": map[string]any{
			"classic": map[string]any{
				"label":       "Klasik Formal",
				"description": "Hitam putih tegas, cocok untuk cetak hemat tinta.",
				"design": map[string]any{
					"theme":             "classic",
					"accent_color":      "#333333",
					"header_bg_color":   "#ffffff",
					"header_text_color": "#111827",
					"title_bg_color":    "#e5e7eb",
					"title_text_color":  "#111827",
					"border_color":      "#333333",
					"border_style":      "solid",
					"border_width":      2,
					"border_radius":     8,
					"font_family":       "arial",
					"font_size":         11,
				},
			},
			"modern": map[string]any{
				"label":       "Modern Berwarna",
				"description": "Header berwarna biru elegan dengan sudut membulat.",
				"design": map[string]any{
					"theme":             "modern",
					"accent_color":      "#1d4ed8",
					"header_bg_color":   "#1e3a8a",
					"header_text_color": "#ffffff",
					"title_bg_color":    "#dbeafe",
					"title_text_color":  "#1e40af",
					"border_color":      "#cbd5e1",
					"border_style":      "solid",
					"border_width":      1,
					"border_radius":     10,
					"font_family":       "quicksand",
					"font_size":         10.5,
				},
			},
			"official": map[string]any{
				"label":       "Resmi / Kop Sekolah",
				"description": "Bingkai ganda resmi dengan tipografi serif formal.",
				"design": map[string]any{
					"theme":             "official",
					"accent_color":      "#0f172a",
					"header_bg_color":   "#ffffff",
					"header_text_color": "#0f172a",
					"title_bg_color":    "#f8fafc",
					"title_text_color":  "#0f172a",
					"border_color":      "#0f172a",
					"border_style":      "double",
					"border_width":      3,
					"border_radius":     0,
					"font_family":       "times",
					"font_size":         11,
				},
			},
			"compact": map[string]any{
				"label":       "Kompak & Garis Potong",
				"description": "Ukuran ringkas dengan garis putus-putus siap gunting.",
				"design": map[string]any{
					"theme":             "compact",
					"accent_color":      "#0f766e",
					"header_bg_color":   "#f0fdfa",
					"header_text_color": "#134e4a",
					"title_bg_color":    "#ccfbf1",
					"title_text_color":  "#115e59",
					"border_color":      "#64748b",
					"border_style":      "dashed",
					"border_width":      1,
					"border_radius":     4,
					"font_family":       "arial",
					"font_size":         9.5,
				},
			},
		},
	}
}

func DefaultExamCardConfig() map[string]any {
	return map[string]any{
		"layout": map[string]any{
			"paper_size":     "A4",
			"columns":        2,
			"card_preset":    "medium",
			"card_width_mm":  90.0,
			"card_height_mm": 62.0,
			"gap_mm":         6.0,
		},
		"design": map[string]any{
			"theme":             "classic",
			"accent_color":      "#333333",
			"header_bg_color":   "#ffffff",
			"header_text_color": "#111827",
			"title_bg_color":    "#e5e7eb",
			"title_text_color":  "#111827",
			"border_color":      "#333333",
			"border_style":      "solid",
			"border_width":      2,
			"border_radius":     8,
			"font_family":       "arial",
			"font_size":         11,
			"secondary_logo":    nil,
		},
		"header": map[string]any{
			"card_title":    "KARTU PESERTA UJIAN",
			"exam_subtitle": "UJIAN BERBASIS KOMPUTER",
			"show_logo":     true,
		},
		"fields": map[string]any{
			"show_nisn":     true,
			"show_name":     true,
			"show_class":    true,
			"show_gender":   true,
			"show_password": true,
		},
		"extras": map[string]any{
			"show_qr":         true,
			"qr_content":      "nisn", // "nisn" | "login_info"
			"show_signature":  false,
			"signature_label": "Kepala Sekolah / Panitia",
			"signature_name":  "",
			"signature_image": nil,
			"footer_note":     "Harap dibawa saat mengikuti ujian.",
		},
	}
}

func ResolveExamCardConfig(storedJSON json.RawMessage, overrides map[string]any) map[string]any {
	base := DefaultExamCardConfig()
	if len(storedJSON) > 0 && string(storedJSON) != "null" {
		var saved map[string]any
		if err := json.Unmarshal(storedJSON, &saved); err == nil {
			mergeNestedMaps(base, saved)
		}
	}
	if len(overrides) > 0 {
		mergeNestedMaps(base, overrides)
	}
	return base
}

func mergeNestedMaps(dst, src map[string]any) {
	for k, v := range src {
		if srcSub, ok := v.(map[string]any); ok {
			if dstSub, ok := dst[k].(map[string]any); ok {
				mergeNestedMaps(dstSub, srcSub)
				continue
			}
		}
		dst[k] = v
	}
}

func GenerateQRDataURI(payload string) (string, error) {
	pngBytes, err := qrcode.Encode(payload, qrcode.Medium, 160)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}
