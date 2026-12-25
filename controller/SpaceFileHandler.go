package controller

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"cciicc/service"
	"cciicc/types"
)

var allowedFileMIME = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".mp3":  "audio/mpeg",
	".wav":  "audio/wav",
	".ogg":  "audio/ogg",
	".mp4":  "video/mp4",
	".webm": "video/webm",
}

func sanitizeDownloadFilename(name, fallback string) string {
	name = strings.TrimSpace(filepath.Base(name))
	if name == "" || name == "." || name == "/" {
		return fallback
	}
	var b strings.Builder
	for _, r := range name {
		if r < 32 || r == '"' || r == '\\' || r == '/' || r == ';' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return fallback
	}
	return out
}

func SpaceFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := RequireSession(r)
	if !ok {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	space, exists := service.GetSpaceSnapshot(user.User_related_spaceid)
	if !exists || space.Sp_file_status == types.SP_FILESTATUS_NONE || space.Sp_file_status == types.SP_FILESTATUS_TEXT {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	safeID := filepath.Base(user.User_related_spaceid)
	var diskExt, mimeType, disposition string

	if space.Sp_file_status == types.SP_FILESTATUS_DOWNLOAD {
		// Generic file: always stored as .bin and strictly sandboxed/downloaded to prevent XSS or browser execution
		diskExt = ".bin"
		mimeType = "application/octet-stream"
		disposition = "attachment"
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("X-Download-Options", "noopen")
	} else {
		ext := strings.ToLower(space.Sp_file_ext)
		var validExt bool
		mimeType, validExt = allowedFileMIME[ext]
		if !validExt {
			http.Error(w, "Unsupported file type", http.StatusForbidden)
			return
		}
		diskExt = ext
		disposition = "inline"
		if r.URL.Query().Get("download") == "1" {
			disposition = "attachment"
		}
	}

	hostDir, err := filepath.Abs(filepath.Join("wwwfiles", "host_file"))
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	spaceFilepath, err := filepath.Abs(filepath.Join(hostDir, safeID+diskExt))
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if rel, err := filepath.Rel(hostDir, spaceFilepath); err != nil || strings.HasPrefix(rel, "..") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	file, err := os.Open(spaceFilepath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil || fileInfo.IsDir() {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	fallbackExt := space.Sp_file_ext
	if fallbackExt == "" {
		fallbackExt = ".bin"
	}
	displayName := sanitizeDownloadFilename(space.Sp_file_name, safeID+fallbackExt)
	asciiFallback := safeID + sanitizeExtDisplay(fallbackExt)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disposition, asciiFallback, url.PathEscape(displayName)))
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "private, no-store")

	// Do NOT set Content-Length manually so http.ServeContent handles 206 Partial Content cleanly.
	http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), file)
}
