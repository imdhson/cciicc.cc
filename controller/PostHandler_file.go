package controller

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cciicc/service"
	"cciicc/storage"
	"cciicc/types"
)

func validateFileMagic(ext string, header []byte) bool {
	if len(header) == 0 {
		return false
	}
	switch ext {
	case ".pdf":
		trimmed := bytes.TrimPrefix(header, []byte{0xef, 0xbb, 0xbf})
		return bytes.HasPrefix(trimmed, []byte("%PDF-"))
	case ".png":
		return bytes.HasPrefix(header, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	case ".jpg", ".jpeg":
		return len(header) >= 3 && header[0] == 0xff && header[1] == 0xd8 && header[2] == 0xff
	case ".gif":
		return bytes.HasPrefix(header, []byte("GIF87a")) || bytes.HasPrefix(header, []byte("GIF89a"))
	case ".webp":
		return len(header) >= 12 && bytes.Equal(header[0:4], []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WEBP"))
	case ".wav":
		return len(header) >= 12 && bytes.Equal(header[0:4], []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WAVE"))
	case ".ogg":
		return bytes.HasPrefix(header, []byte("OggS"))
	case ".mp3":
		return bytes.HasPrefix(header, []byte("ID3")) || (len(header) >= 2 && header[0] == 0xff && (header[1]&0xe0) == 0xe0)
	case ".mp4":
		return len(header) >= 12 && bytes.Equal(header[4:8], []byte("ftyp"))
	case ".webm":
		return len(header) >= 4 && header[0] == 0x1a && header[1] == 0x45 && header[2] == 0xdf && header[3] == 0xa3
	default:
		return false
	}
}

func fileStatusFromExt(ext string) types.Sp_file_status {
	switch ext {
	case ".pdf":
		return types.SP_FILESTATUS_PDF
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return types.SP_FILESTATUS_IMAGE
	case ".mp3", ".wav", ".ogg":
		return types.SP_FILESTATUS_AUDIO
	case ".mp4", ".webm":
		return types.SP_FILESTATUS_VIDEO
	default:
		return types.SP_FILESTATUS_DOWNLOAD
	}
}

func sanitizeExtDisplay(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if len(ext) > 16 {
		ext = ext[:16]
	}
	var b strings.Builder
	for _, r := range ext {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// hostFileUsageExcluding returns current total bytes used in wwwfiles/host_file excluding safeSpaceID's existing files and temp files.
func hostFileUsageExcluding(safeSpaceID string) int64 {
	entries, err := os.ReadDir("wwwfiles/host_file")
	if err != nil {
		return 0
	}
	var total int64
	prefix := safeSpaceID + "."
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, prefix) || strings.HasPrefix(name, "upload-") {
			continue
		}
		if info, err := entry.Info(); err == nil {
			total += info.Size()
		}
	}
	return total
}

var (
	errInvalidSignature = errors.New("파일 내용이 확장자와 일치하지 않습니다")
	errNoUploadFile     = errors.New("업로드할 파일이 없습니다")
	errEmptyUploadFile  = errors.New("비어 있는 파일은 업로드할 수 없습니다")
	errFileTooLarge     = errors.New("파일 크기가 허용된 최대 용량을 초과했습니다")
	errDiskQuotaReached = errors.New("서버 전체 저장 공간 한도에 도달했습니다. 잠시 후 다시 시도해주세요")
)

type uploadedFileMeta struct {
	Ext      string
	OrigName string
	Status   types.Sp_file_status
	Size     int64
	SHA256   string
}

func saveUploadedFileStreaming(r *http.Request, spaceID string, maxBytes int64, maxTotalBytes int64) (uploadedFileMeta, error) {
	var meta uploadedFileMeta
	mr, err := r.MultipartReader()
	if err != nil {
		return meta, fmt.Errorf("multipart error: %w", err)
	}

	safeSpaceID := filepath.Base(spaceID)
	if safeSpaceID == "" || safeSpaceID == "." || safeSpaceID == "/" {
		return meta, errors.New("invalid space id")
	}

	// Enforce remaining global disk quota before streaming to disk
	otherUsage := hostFileUsageExcluding(safeSpaceID)
	remainingQuota := maxTotalBytes - otherUsage
	if remainingQuota <= 0 {
		return meta, errDiskQuotaReached
	}
	effectiveMax := maxBytes
	quotaBound := false
	if remainingQuota < effectiveMax {
		effectiveMax = remainingQuota
		quotaBound = true
	}

	for {
		part, perr := mr.NextPart()
		if perr == io.EOF {
			break
		}
		if perr != nil {
			var maxErr *http.MaxBytesError
			if errors.As(perr, &maxErr) {
				return meta, errFileTooLarge
			}
			return meta, perr
		}

		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}

		rawName := filepath.Base(part.FileName())
		ext := sanitizeExtDisplay(filepath.Ext(rawName))
		_, isInlinePreview := allowedFileMIME[ext]
		status := fileStatusFromExt(ext)
		origName := TruncateRunes(sanitizeDownloadFilename(rawName, safeSpaceID+ext), 120)

		// Read initial header bytes; strictly verify magic bytes for inline preview formats
		header := make([]byte, 512)
		n, readErr := io.ReadFull(part, header)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			_ = part.Close()
			var maxErr *http.MaxBytesError
			if errors.As(readErr, &maxErr) {
				return meta, errFileTooLarge
			}
			return meta, readErr
		}
		header = header[:n]
		if len(header) == 0 {
			_ = part.Close()
			return meta, errEmptyUploadFile
		}
		if isInlinePreview && !validateFileMagic(ext, header) {
			_ = part.Close()
			return meta, errInvalidSignature
		}

		if err := storage.MakeDir_host_file(); err != nil {
			_ = part.Close()
			return meta, err
		}

		tmpFile, err := os.CreateTemp("wwwfiles/host_file", "upload-*.tmp")
		if err != nil {
			_ = part.Close()
			return meta, err
		}
		tmpPath := tmpFile.Name()
		cleanupTmp := func() {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}

		// Explicitly harden uploaded file permissions before rename
		_ = storage.HardenUploadedFile(tmpPath)

		hasher := sha256.New()
		mw := io.MultiWriter(tmpFile, hasher)

		if _, err := mw.Write(header); err != nil {
			cleanupTmp()
			_ = part.Close()
			return meta, err
		}

		limited := io.LimitReader(part, effectiveMax-int64(len(header))+1)
		written, copyErr := io.Copy(mw, limited)
		_ = part.Close()

		if copyErr != nil {
			cleanupTmp()
			var maxErr *http.MaxBytesError
			if errors.As(copyErr, &maxErr) {
				return meta, errFileTooLarge
			}
			return meta, copyErr
		}

		totalSize := int64(len(header)) + written
		if totalSize > effectiveMax {
			cleanupTmp()
			if quotaBound && totalSize <= maxBytes {
				return meta, errDiskQuotaReached
			}
			return meta, errFileTooLarge
		}
		if err := tmpFile.Close(); err != nil {
			_ = os.Remove(tmpPath)
			return meta, err
		}
		// Remove previous host file(s) for this space before moving the new file into place
		_ = storage.Delete_space_host_file(safeSpaceID)

		// Store inline preview files with their allowlisted extension, and all generic download files safely as .bin
		diskExt := ".bin"
		if isInlinePreview {
			diskExt = ext
		}
		dstPath := filepath.Join("wwwfiles", "host_file", safeSpaceID+diskExt)
		if err := os.Rename(tmpPath, dstPath); err != nil {
			_ = os.Remove(tmpPath)
			return meta, err
		}
		_ = storage.HardenUploadedFile(dstPath)

		digest := hex.EncodeToString(hasher.Sum(nil))
		log.Printf("upload ok space=%s file=%q size=%d status=%d sha256=%s", safeSpaceID, origName, totalSize, status, digest[:12])

		meta = uploadedFileMeta{
			Ext:      ext,
			OrigName: origName,
			Status:   status,
			Size:     totalSize,
			SHA256:   digest,
		}
		return meta, nil
	}

	return meta, errNoUploadFile
}

func PostHandler_file(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "호스트 권한이 필요합니다")
		return
	}

	if !service.UploadLimiter.Allow(user.User_sessionkey) {
		WriteJSONError(w, http.StatusTooManyRequests, "업로드 요청이 너무 많습니다. 잠시 후 다시 시도해주세요")
		return
	}

	maxBytes := MaxUploadBytes()
	maxTotalBytes := MaxTotalUploadBytes()
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(2<<20))

	meta, err := saveUploadedFileStreaming(r, user.User_related_spaceid, maxBytes, maxTotalBytes)
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, errInvalidSignature), errors.Is(err, errNoUploadFile), errors.Is(err, errEmptyUploadFile):
			status = http.StatusBadRequest
		case errors.Is(err, errFileTooLarge):
			status = http.StatusRequestEntityTooLarge
		case errors.Is(err, errDiskQuotaReached):
			status = http.StatusInsufficientStorage
		}
		service.ErrHandler(err, "PostHandler_file upload")
		WriteJSONError(w, status, err.Error())
		return
	}

	version := time.Now().UnixNano()

	err = service.UpdateSpace(user.User_related_spaceid, func(space *types.Space) error {
		space.Sp_file_ext = meta.Ext
		space.Sp_file_name = meta.OrigName
		space.Sp_file_size = meta.Size
		space.Sp_file_sha256 = meta.SHA256
		space.Sp_file_status = meta.Status
		space.Sp_file_context = 1
		space.Sp_file_version = version
		space.Sp_media_time = 0
		space.Sp_media_paused = true
		return nil
	})
	if err != nil {
		service.ErrHandler(err, "PostHandler_file updateSpace")
		WriteJSONError(w, http.StatusNotFound, "space를 찾을 수 없습니다")
		return
	}

	wsPayload := types.New_Sp_ws_type_file_new_detail(meta.Status, meta.Ext, meta.OrigName, meta.Size, meta.SHA256, version)
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "PostHandler_file broadcast")
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"fileStatus":  meta.Status,
		"fileExt":     meta.Ext,
		"fileName":    meta.OrigName,
		"fileSize":    meta.Size,
		"fileSha256":  meta.SHA256,
		"fileVersion": version,
	})
}
