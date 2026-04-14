package handler

import (
	"bytes"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var allowedImageExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".bmp":  true,
}

var allowedImageContentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
	"image/bmp":  true,
}

func asString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

func asInt(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	case string:
		parsed, _ := strconv.Atoi(strings.TrimSpace(v))
		return parsed
	default:
		return 0
	}
}

func ensureDir(path string) error {
	if path == "" {
		return nil
	}
	resolved := path
	if !filepath.IsAbs(resolved) {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		resolved = filepath.Join(cwd, resolved)
	}
	return os.MkdirAll(resolved, 0o755)
}

func verifyMagicBytes(ext string, head []byte) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return len(head) >= 3 && bytes.Equal(head[:3], []byte{0xFF, 0xD8, 0xFF})
	case ".png":
		return len(head) >= 8 && bytes.Equal(head[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
	case ".gif":
		return len(head) >= 6 && (bytes.Equal(head[:6], []byte("GIF87a")) || bytes.Equal(head[:6], []byte("GIF89a")))
	case ".webp":
		return len(head) >= 12 && bytes.Equal(head[:4], []byte("RIFF")) && bytes.Equal(head[8:12], []byte("WEBP"))
	case ".bmp":
		return len(head) >= 2 && bytes.Equal(head[:2], []byte("BM"))
	default:
		return false
	}
}

func normalizeContentType(value string) string {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(value))
	if err != nil {
		return strings.ToLower(strings.TrimSpace(value))
	}
	return strings.ToLower(mediaType)
}

func uploadLimitLabel(limit int64) string {
	if limit <= 0 {
		return "0B"
	}
	if limit%(1024*1024) == 0 {
		return strconv.FormatInt(limit/(1024*1024), 10) + "MB"
	}
	if limit%1024 == 0 {
		return strconv.FormatInt(limit/1024, 10) + "KB"
	}
	return strconv.FormatInt(limit, 10) + "B"
}
