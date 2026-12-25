package controller

import (
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func AssetsHanlder(w http.ResponseWriter, r *http.Request, reqPath string) {
	// Normalize slashes and clean POSIX URL path (avoids Windows UNC // handling in filepath.Clean)
	slashPath := strings.ReplaceAll(reqPath, "\\", "/")
	cleanURLPath := path.Clean("/" + slashPath)
	relPath := strings.TrimPrefix(cleanURLPath, "/")

	// Security: block empty paths, traversal, host_file disclosure, and raw templates outside assets/
	if relPath == "" || relPath == "." || strings.HasPrefix(relPath, "..") {
		serveAssetNotFound(w, r)
		return
	}
	lowerRel := strings.ToLower(relPath)
	if strings.HasPrefix(lowerRel, "host_file") || strings.Contains(lowerRel, "/host_file") {
		serveAssetNotFound(w, r)
		return
	}
	// If request started with /assets or assets, strictly confine it inside wwwfiles/assets/
	trimmedOrig := strings.ToLower(strings.TrimLeft(slashPath, "/"))
	if (trimmedOrig == "assets" || strings.HasPrefix(trimmedOrig, "assets/")) && !strings.HasPrefix(lowerRel, "assets/") {
		serveAssetNotFound(w, r)
		return
	}
	// Never expose top-level Go HTML templates directly via AssetsHanlder
	if !strings.HasPrefix(lowerRel, "assets/") && strings.HasSuffix(lowerRel, ".html") {
		serveAssetNotFound(w, r)
		return
	}

	wwwRoot, err := filepath.Abs("wwwfiles")
	if err != nil {
		serveAssetNotFound(w, r)
		return
	}
	fullPath, err := filepath.Abs(filepath.Join(wwwRoot, filepath.FromSlash(relPath)))
	if err != nil {
		serveAssetNotFound(w, r)
		return
	}
	relCheck, err := filepath.Rel(wwwRoot, fullPath)
	if err != nil || relCheck == "." || strings.HasPrefix(relCheck, "..") {
		serveAssetNotFound(w, r)
		return
	}

	f, err := os.Open(fullPath)
	if err != nil {
		serveAssetNotFound(w, r)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		serveAssetNotFound(w, r)
		return
	}

	ext := strings.ToLower(filepath.Ext(info.Name()))
	switch ext {
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".gif":
		w.Header().Set("Content-Type", "image/gif")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	case ".ico":
		w.Header().Set("Content-Type", "image/x-icon")
	case ".woff2":
		w.Header().Set("Content-Type", "font/woff2")
	case ".woff":
		w.Header().Set("Content-Type", "font/woff")
	case ".js", ".mjs":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".css", ".scss":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".mp4":
		w.Header().Set("Content-Type", "video/mp4")
	case ".webm":
		w.Header().Set("Content-Type", "video/webm")
	case ".mp3":
		w.Header().Set("Content-Type", "audio/mpeg")
	case ".wav":
		w.Header().Set("Content-Type", "audio/wav")
	case ".ogg":
		w.Header().Set("Content-Type", "audio/ogg")
	default:
		if ct := mime.TypeByExtension(ext); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
	}

	if strings.HasPrefix(lowerRel, "assets/space_qr/") {
		w.Header().Set("Cache-Control", "no-cache")
	} else if strings.HasPrefix(lowerRel, "assets/fonts/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}

	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func serveAssetNotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	ErrorPageHandler(w, r)
}

func DotFileType(in string) string {
	for i := len(in) - 1; i >= 0; i-- {
		if in[i] == '.' {
			return in[i+1:]
		}
	}
	return ""
}
