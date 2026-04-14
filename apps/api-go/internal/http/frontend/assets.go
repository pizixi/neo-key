package frontend

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const staticRoutePlaceholder = "__route__"

var dynamicRoutePrefixes = []string{
	"/pay/",
	"/product/",
}

//go:embed all:dist
var embeddedFiles embed.FS

var assetFS = mustSub(embeddedFiles, "dist")

func mustSub(root fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(root, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func Serve(c *gin.Context) {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		c.Status(http.StatusNotFound)
		return
	}

	filePath, status := resolveAssetPath(c.Request.URL.Path)
	data, err := fs.ReadFile(assetFS, filePath)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	contentType := mime.TypeByExtension(path.Ext(filePath))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	if strings.HasPrefix(filePath, "_next/static/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}

	c.Data(status, contentType, data)
}

func resolveAssetPath(requestPath string) (string, int) {
	cleanPath := path.Clean("/" + strings.TrimSpace(requestPath))
	if cleanPath == "/" {
		return "index.html", http.StatusOK
	}

	for _, candidate := range assetCandidates(cleanPath) {
		if assetExists(candidate) {
			return candidate, http.StatusOK
		}
	}

	if placeholderPath, ok := replaceDynamicSegmentWithPlaceholder(cleanPath); ok {
		for _, candidate := range assetCandidates(placeholderPath) {
			if assetExists(candidate) {
				return candidate, http.StatusOK
			}
		}
	}

	if assetExists("404.html") {
		return "404.html", http.StatusNotFound
	}

	return "index.html", http.StatusNotFound
}

func assetCandidates(cleanPath string) []string {
	candidates := fileCandidates(cleanPath)
	candidates = append(candidates, expandedRSCFileCandidates(cleanPath)...)
	return slices.Compact(candidates)
}

func fileCandidates(cleanPath string) []string {
	trimmed := strings.TrimPrefix(cleanPath, "/")
	if trimmed == "" {
		return []string{"index.html"}
	}

	if ext := path.Ext(trimmed); ext != "" {
		return []string{trimmed}
	}

	return []string{
		path.Join(trimmed, "index.html"),
		trimmed + ".html",
	}
}

func expandedRSCFileCandidates(cleanPath string) []string {
	trimmed := strings.TrimPrefix(cleanPath, "/")
	dir, file := path.Split(trimmed)
	if path.Ext(file) != ".txt" || !strings.HasPrefix(file, "__next.") {
		return nil
	}

	nameWithoutExt := strings.TrimSuffix(file, ".txt")
	parts := strings.Split(nameWithoutExt, ".")
	if len(parts) < 3 {
		return nil
	}

	specialDir := strings.Join(parts[:2], ".")
	rest := parts[2:]
	targetParts := make([]string, 0, len(rest)+2)
	if dir != "" {
		targetParts = append(targetParts, strings.TrimSuffix(dir, "/"))
	}
	targetParts = append(targetParts, specialDir)
	if len(rest) > 1 {
		targetParts = append(targetParts, rest[:len(rest)-1]...)
	}
	targetParts = append(targetParts, rest[len(rest)-1]+".txt")

	return []string{path.Join(targetParts...)}
}

func replaceDynamicSegmentWithPlaceholder(cleanPath string) (string, bool) {
	for _, prefix := range dynamicRoutePrefixes {
		if !strings.HasPrefix(cleanPath, prefix) || len(cleanPath) <= len(prefix) {
			continue
		}

		rest := strings.TrimPrefix(cleanPath, prefix)
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 0 || parts[0] == "" {
			return "", false
		}

		placeholderPath := prefix + staticRoutePlaceholder
		if len(parts) == 2 && parts[1] != "" {
			placeholderPath = path.Join(placeholderPath, parts[1])
		}

		return placeholderPath, true
	}

	return "", false
}

func assetExists(name string) bool {
	_, err := fs.Stat(assetFS, name)
	return err == nil
}
