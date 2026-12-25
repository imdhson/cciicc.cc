package service

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"cciicc/types"
)

const (
	defaultLogDir    = "logs"
	legacyLogPath    = "server.log"
	logFilePrefix    = "server-"
	legacyFilePrefix = "server-legacy-"
	logDateLayout    = "2006-01-02"
)

// DailyRotatingLogWriter writes logs to daily files under dir (server-YYYY-MM-DD.log)
// and automatically deletes log files older than retentionDays.
type DailyRotatingLogWriter struct {
	mu            sync.Mutex
	dir           string
	retentionDays int
	nowFn         func() time.Time
	currentDate   string
	file          *os.File
}

func NewDailyRotatingLogWriter(dir string, retentionDays int) (*DailyRotatingLogWriter, error) {
	if retentionDays <= 0 {
		retentionDays = types.LOG_RETENTION_DAYS
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	w := &DailyRotatingLogWriter{
		dir:           dir,
		retentionDays: retentionDays,
		nowFn:         time.Now,
	}
	if err := w.rotateLocked(w.nowFn()); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *DailyRotatingLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.nowFn()
	today := now.Format(logDateLayout)
	if w.file == nil || today != w.currentDate {
		if err := w.rotateLocked(now); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

func (w *DailyRotatingLogWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		err := w.file.Close()
		w.file = nil
		return err
	}
	return nil
}

func (w *DailyRotatingLogWriter) rotateLocked(now time.Time) error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	dateStr := now.Format(logDateLayout)
	targetPath := filepath.Join(w.dir, logFilePrefix+dateStr+".log")
	f, err := os.OpenFile(targetPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	w.file = f
	w.currentDate = dateStr
	CleanupExpiredLogs(w.dir, w.retentionDays, now)
	return nil
}

// MigrateLegacyLog moves a root-level legacy server.log into logDir with its modification date
// so it participates in the retentionDays automatic cleanup policy.
func MigrateLegacyLog(legacyPath, logDir string) error {
	info, err := os.Stat(legacyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.IsDir() {
		return nil
	}
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	modTime := info.ModTime()
	dateStr := modTime.Format(logDateLayout)
	dst := filepath.Join(logDir, legacyFilePrefix+dateStr+".log")
	for idx := 1; ; idx++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		}
		dst = filepath.Join(logDir, fmt.Sprintf("%s%s-%d.log", legacyFilePrefix, dateStr, idx))
	}

	if err := os.Rename(legacyPath, dst); err == nil {
		_ = os.Chmod(dst, 0600)
		return nil
	}

	// Cross-device fallback: copy contents and preserve original modification time.
	srcFile, err := os.Open(legacyPath)
	if err != nil {
		return err
	}
	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		_ = srcFile.Close()
		return err
	}
	_, copyErr := io.Copy(dstFile, srcFile)
	_ = srcFile.Close()
	closeErr := dstFile.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(dst)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	_ = os.Chtimes(dst, modTime, modTime)
	_ = os.Remove(legacyPath)
	return nil
}

// parseLogDate extracts a YYYY-MM-DD date from server-YYYY-MM-DD.log or server-legacy-YYYY-MM-DD(-N).log.
func parseLogDate(name string, loc *time.Location) (time.Time, bool) {
	if !strings.HasSuffix(name, ".log") {
		return time.Time{}, false
	}
	var rest string
	switch {
	case strings.HasPrefix(name, legacyFilePrefix):
		rest = strings.TrimPrefix(name, legacyFilePrefix)
	case strings.HasPrefix(name, logFilePrefix):
		rest = strings.TrimPrefix(name, logFilePrefix)
	default:
		return time.Time{}, false
	}
	if len(rest) < len(logDateLayout) {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation(logDateLayout, rest[:len(logDateLayout)], loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// CleanupExpiredLogs deletes rotated and migrated log files older than retentionDays.
func CleanupExpiredLogs(logDir string, retentionDays int, now time.Time) int {
	if retentionDays <= 0 {
		retentionDays = types.LOG_RETENTION_DAYS
	}
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return 0
	}

	todayName := logFilePrefix + now.Format(logDateLayout) + ".log"
	cutoffDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -retentionDays)
	cutoffTime := now.Add(-time.Duration(retentionDays) * 24 * time.Hour)

	removed := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == todayName {
			continue
		}
		if !strings.HasSuffix(name, ".log") || !strings.HasPrefix(name, logFilePrefix) {
			continue
		}

		expired := false
		if fileDate, ok := parseLogDate(name, now.Location()); ok {
			if fileDate.Before(cutoffDate) {
				expired = true
			}
		} else if info, err := entry.Info(); err == nil {
			if info.ModTime().Before(cutoffTime) {
				expired = true
			}
		}

		if expired {
			if err := os.Remove(filepath.Join(logDir, name)); err == nil {
				removed++
			}
		}
	}
	return removed
}

func Logging(i string) {
	log.Println(i)
}

func Logger() {
	if err := MigrateLegacyLog(legacyLogPath, defaultLogDir); err != nil {
		ErrHandler(err, "MigrateLegacyLog")
	}

	rotWriter, err := NewDailyRotatingLogWriter(defaultLogDir, types.LOG_RETENTION_DAYS)
	if err != nil {
		ErrHandler(err, "log_err")
		log.SetOutput(os.Stdout)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stdout, rotWriter))

	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			CleanupExpiredLogs(defaultLogDir, types.LOG_RETENTION_DAYS, time.Now())
		}
	}()
}
