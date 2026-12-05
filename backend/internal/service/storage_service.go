package service

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"cbt-backend/internal/config"
	_ "golang.org/x/image/webp"
)

const MaxImageBytes = 5 * 1024 * 1024 // 5 MB

var ErrInvalidImage = errors.New("file gambar tidak valid atau format tidak didukung (gunakan JPG, PNG, GIF, atau WebP maksimal 5MB)")

var base64ImgTagRe = regexp.MustCompile(`(?is)<img([^>]*?)src\s*=\s*["']data:image/[^;]+;base64,([^"']+)["']([^>]*)>`)

type StorageService struct {
	questionsDir string
	settingsDir  string
	templatesDir string
}

func NewStorageService(cfg *config.Config) *StorageService {
	base, _ := filepath.Abs(cfg.StoragePath)
	qDir := filepath.Join(base, "questions")
	sDir := filepath.Join(base, "settings")
	tDir := filepath.Join(base, "templates")
	_ = os.MkdirAll(qDir, 0o755)
	_ = os.MkdirAll(sDir, 0o755)
	_ = os.MkdirAll(tDir, 0o755)

	return &StorageService{
		questionsDir: qDir,
		settingsDir:  sDir,
		templatesDir: tDir,
	}
}

func (s *StorageService) TemplatesDir() string {
	return s.templatesDir
}

func (s *StorageService) DetectValidImageExtension(data []byte) (string, bool) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return "", false
	}

	mimeType := http.DetectContentType(data)
	var ext string
	switch mimeType {
	case "image/jpeg":
		ext = "jpg"
	case "image/png":
		ext = "png"
	case "image/gif":
		ext = "gif"
	case "image/webp":
		ext = "webp"
	default:
		return "", false
	}

	// Verify actual image header integrity
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return "", false
	}
	return ext, true
}

func (s *StorageService) StoreQuestionImageBytes(data []byte) (string, error) {
	ext, ok := s.DetectValidImageExtension(data)
	if !ok {
		return "", ErrInvalidImage
	}

	rnd := make([]byte, 20)
	if _, err := rand.Read(rnd); err != nil {
		return "", err
	}
	filename := hex.EncodeToString(rnd) + "." + ext
	target := filepath.Join(s.questionsDir, filename)
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", err
	}
	return filename, nil
}

func (s *StorageService) DeleteQuestionImage(filename *string) {
	if filename == nil || strings.TrimSpace(*filename) == "" {
		return
	}
	base := filepath.Base(strings.TrimSpace(*filename))
	if base == "" || base == "." || base == "/" {
		return
	}
	_ = os.Remove(filepath.Join(s.questionsDir, base))
}

func (s *StorageService) StoreSettingsImageBytes(data []byte) (string, error) {
	ext, ok := s.DetectValidImageExtension(data)
	if !ok {
		return "", ErrInvalidImage
	}

	rnd := make([]byte, 20)
	if _, err := rand.Read(rnd); err != nil {
		return "", err
	}
	filename := hex.EncodeToString(rnd) + "." + ext
	target := filepath.Join(s.settingsDir, filename)
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", err
	}
	return filename, nil
}

func (s *StorageService) DeleteSettingsImage(filename *string) {
	if filename == nil || strings.TrimSpace(*filename) == "" {
		return
	}
	base := filepath.Base(strings.TrimSpace(*filename))
	if base == "" || base == "." || base == "/" {
		return
	}
	_ = os.Remove(filepath.Join(s.settingsDir, base))
}

// ProcessInlineHTMLImages extracts embedded data:image/...;base64,... tags into physical files.
func (s *StorageService) ProcessInlineHTMLImages(htmlContent string) (string, error) {
	if !strings.Contains(strings.ToLower(htmlContent), "data:image/") {
		return htmlContent, nil
	}

	var processErr error
	result := base64ImgTagRe.ReplaceAllStringFunc(htmlContent, func(fullMatch string) string {
		if processErr != nil {
			return fullMatch
		}
		sub := base64ImgTagRe.FindStringSubmatch(fullMatch)
		if len(sub) < 4 {
			return fullMatch
		}
		prefixAttrs := sub[1]
		b64Payload := strings.ReplaceAll(strings.TrimSpace(sub[2]), " ", "+")
		suffixAttrs := sub[3]

		rawBytes, err := base64.StdEncoding.DecodeString(b64Payload)
		if err != nil {
			rawBytes, err = base64.RawStdEncoding.DecodeString(b64Payload)
		}
		if err != nil {
			processErr = fmt.Errorf("gambar inline pada teks soal tidak dapat didecode")
			return fullMatch
		}

		filename, err := s.StoreQuestionImageBytes(rawBytes)
		if err != nil {
			processErr = err
			return fullMatch
		}

		return fmt.Sprintf(`<img%ssrc="/storage/questions/%s"%s>`, prefixAttrs, filename, suffixAttrs)
	})

	if processErr != nil {
		return "", processErr
	}
	return result, nil
}
