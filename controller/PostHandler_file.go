package controller

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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
		return types.SP_FILESTATUS_NONE
	}
}

var (
	errInvalidExtension = errors.New("지원하지 않는 파일 형식입니다")
	errInvalidSignature = errors.New("파일 내용이 확장자와 일치하지 않습니다")
	errNoUploadFile     = errors.New("업로드할 파일이 없습니다")
	errFileTooLarge     = errors.New("파일 크기가 허용된 최대 용량을 초과했습니다")
)

func saveUploadedFileStreaming(r *http.Request, spaceID string, maxBytes int64) (ext string, origName string, err error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return "", "", fmt.Errorf("multipart error: %w", err)
	}

	safeSpaceID := filepath.Base(spaceID)
	if safeSpaceID == "" || safeSpaceID == "." || safeSpaceID == "/" {
		return "", "", errors.New("invalid space id")
	}

	for {
		part, perr := mr.NextPart()
		if perr == io.EOF {
			break
		}
		if perr != nil {
			var maxErr *http.MaxBytesError
			if errors.As(perr, &maxErr) {
				return "", "", errFileTooLarge
			}
			return "", "", perr
		}

		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}

		rawName := filepath.Base(part.FileName())
		ext = strings.ToLower(filepath.Ext(rawName))
		if _, ok := allowedFileMIME[ext]; !ok {
			_ = part.Close()
			return "", "", errInvalidExtension
		}
		origName = TruncateRunes(sanitizeDownloadFilename(rawName, safeSpaceID+ext), 120)

		// Read initial header bytes for magic-number signature verification
		header := make([]byte, 512)
		n, readErr := io.ReadFull(part, header)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			_ = part.Close()
			var maxErr *http.MaxBytesError
			if errors.As(readErr, &maxErr) {
				return "", "", errFileTooLarge
			}
			return "", "", readErr
		}
		header = header[:n]
		if !validateFileMagic(ext, header) {
			_ = part.Close()
			return "", "", errInvalidSignature
		}

		if err := storage.MakeDir_host_file(); err != nil {
			_ = part.Close()
			return "", "", err
		}

		tmpFile, err := os.CreateTemp("wwwfiles/host_file", "upload-*.tmp")
		if err != nil {
			_ = part.Close()
			return "", "", err
		}
		tmpPath := tmpFile.Name()
		cleanupTmp := func() {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}

		if _, err := tmpFile.Write(header); err != nil {
			cleanupTmp()
			_ = part.Close()
			return "", "", err
		}

		limited := io.LimitReader(part, maxBytes-int64(len(header))+1)
		written, copyErr := io.Copy(tmpFile, limited)
		_ = part.Close()

		if copyErr != nil {
			cleanupTmp()
			var maxErr *http.MaxBytesError
			if errors.As(copyErr, &maxErr) {
				return "", "", errFileTooLarge
			}
			return "", "", copyErr
		}
		if int64(len(header))+written > maxBytes {
			cleanupTmp()
			return "", "", errFileTooLarge
		}
		if err := tmpFile.Close(); err != nil {
			_ = os.Remove(tmpPath)
			return "", "", err
		}

		// Remove previous host file(s) for this space before moving the new file into place
		_ = storage.Delete_space_host_file(safeSpaceID)

		dstPath := filepath.Join("wwwfiles", "host_file", safeSpaceID+ext)
		if err := os.Rename(tmpPath, dstPath); err != nil {
			_ = os.Remove(tmpPath)
			return "", "", err
		}

		return ext, origName, nil
	}

	return "", "", errNoUploadFile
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
	// Allow slight multipart header overhead above maxBytes
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(2<<20))

	ext, origName, err := saveUploadedFileStreaming(r, user.User_related_spaceid, maxBytes)
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, errInvalidExtension), errors.Is(err, errInvalidSignature), errors.Is(err, errNoUploadFile):
			status = http.StatusBadRequest
		case errors.Is(err, errFileTooLarge):
			status = http.StatusRequestEntityTooLarge
		}
		service.ErrHandler(err, "PostHandler_file upload")
		WriteJSONError(w, status, err.Error())
		return
	}

	fileStatus := fileStatusFromExt(ext)
	version := time.Now().UnixNano()

	err = service.UpdateSpace(user.User_related_spaceid, func(space *types.Space) error {
		space.Sp_file_ext = ext
		space.Sp_file_name = origName
		space.Sp_file_status = fileStatus
		space.Sp_file_context = 1
		space.Sp_file_version = version
		space.Sp_media_time = 0
		space.Sp_media_paused = true
		return nil
	})
	if err != nil {
		service.ErrHandler(err, "PostHandler_file updateSpace")
		WriteJSONError(w, http.StatusNotFound, "공간을 찾을 수 없습니다")
		return
	}

	wsPayload := types.New_Sp_ws_type_file_new_detail(fileStatus, ext, origName, version)
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "PostHandler_file broadcast")
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"fileStatus":  fileStatus,
		"fileExt":     ext,
		"fileName":    origName,
		"fileVersion": version,
	})
}
