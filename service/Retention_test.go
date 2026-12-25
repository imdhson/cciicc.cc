package service

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cciicc/types"
)

func TestDailyLogRotationAnd90DayPurge(t *testing.T) {
	tempDir := t.TempDir()
	logDir := filepath.Join(tempDir, "logs")
	legacyPath := filepath.Join(tempDir, "server.log")

	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	oldLegacyTime := now.AddDate(0, 0, -95)
	if err := os.WriteFile(legacyPath, []byte("old legacy log\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(legacyPath, oldLegacyTime, oldLegacyTime); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyLog(legacyPath, logDir); err != nil {
		t.Fatalf("MigrateLegacyLog failed: %v", err)
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("expected legacy server.log to be moved out of root")
	}

	// Create 91-day-old (should be deleted) and 89-day-old (should be kept) rotated logs
	expiredFile := filepath.Join(logDir, "server-"+now.AddDate(0, 0, -91).Format(logDateLayout)+".log")
	keptFile := filepath.Join(logDir, "server-"+now.AddDate(0, 0, -89).Format(logDateLayout)+".log")
	if err := os.WriteFile(expiredFile, []byte("expired\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keptFile, []byte("kept\n"), 0600); err != nil {
		t.Fatal(err)
	}

	removed := CleanupExpiredLogs(logDir, types.LOG_RETENTION_DAYS, now)
	if removed != 2 {
		t.Fatalf("expected 2 expired logs removed (legacy 95d + rotated 91d), got %d", removed)
	}
	if _, err := os.Stat(expiredFile); !os.IsNotExist(err) {
		t.Errorf("91-day-old log should have been deleted")
	}
	if _, err := os.Stat(keptFile); err != nil {
		t.Errorf("89-day-old log should have been preserved, got err: %v", err)
	}

	// Verify writer rotates across midnight
	writer, err := NewDailyRotatingLogWriter(logDir, types.LOG_RETENTION_DAYS)
	if err != nil {
		t.Fatalf("NewDailyRotatingLogWriter failed: %v", err)
	}
	defer writer.Close()

	day1 := time.Date(2026, 12, 26, 23, 59, 0, 0, time.Local)
	day2 := time.Date(2026, 12, 27, 0, 1, 0, 0, time.Local)
	writer.nowFn = func() time.Time { return day1 }
	if _, err := writer.Write([]byte("line day1\n")); err != nil {
		t.Fatalf("write day1 failed: %v", err)
	}
	writer.nowFn = func() time.Time { return day2 }
	if _, err := writer.Write([]byte("line day2\n")); err != nil {
		t.Fatalf("write day2 failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(logDir, "server-2026-12-26.log")); err != nil {
		t.Errorf("expected day1 log file to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(logDir, "server-2026-12-27.log")); err != nil {
		t.Errorf("expected day2 log file to exist: %v", err)
	}
}

func TestSlidingSessionExpirationAndOrphanCleanup(t *testing.T) {
	now := time.Now()

	types.SpacesMu.Lock()
	spaces := types.GetInstance_spaces()
	origSpaces := *spaces
	*spaces = types.Spaces{
		{
			Sp_id:         "act1",
			Sp_name:       "Active Room",
			Sp_lastupdate: now,
		},
	}
	types.SpacesMu.Unlock()
	defer func() {
		types.SpacesMu.Lock()
		*types.GetInstance_spaces() = origSpaces
		types.SpacesMu.Unlock()
	}()

	types.UsersMu.Lock()
	users := types.GetInstance_users()
	origUsers := *users
	*users = types.Users{
		{
			User_name:            "ActiveUser",
			User_sessionkey:      "sess_active",
			User_related_spaceid: "act1",
			User_created_at:      now.Add(-5 * time.Hour),
			User_last_active:     now.Add(-40 * time.Minute),
		},
		{
			User_name:            "ExpiredUser",
			User_sessionkey:      "sess_expired",
			User_related_spaceid: "act1",
			User_created_at:      now.Add(-8 * time.Hour),
			User_last_active:     now.Add(-7 * time.Hour),
		},
		{
			User_name:            "OrphanUser",
			User_sessionkey:      "sess_orphan",
			User_related_spaceid: "gone9",
			User_created_at:      now.Add(-10 * time.Minute),
			User_last_active:     now.Add(-10 * time.Minute),
		},
	}
	types.UsersMu.Unlock()
	defer func() {
		types.UsersMu.Lock()
		*types.GetInstance_users() = origUsers
		types.UsersMu.Unlock()
	}()

	// Expired session must be rejected immediately
	if _, ok := GetUserFromSession("sess_expired"); ok {
		t.Errorf("expected expired session (>6h inactive) to be rejected")
	}

	// Active session (>30m since last active) should succeed and signal cookie refresh + slide timestamp
	u, ok, shouldRefresh := TouchSessionForCookieRefresh("sess_active")
	if !ok || !shouldRefresh {
		t.Fatalf("expected active session to be valid with shouldRefresh=true, got ok=%v shouldRefresh=%v", ok, shouldRefresh)
	}
	if time.Since(u.User_last_active) > time.Minute {
		t.Errorf("expected User_last_active to slide to now, got %v", u.User_last_active)
	}

	// CleanupStaleSessions must remove both expired and orphan sessions while preserving active
	removed := CleanupStaleSessions(now)
	if removed != 2 {
		t.Fatalf("expected 2 stale/orphan sessions removed, got %d", removed)
	}
	if _, ok := GetUserFromSession("sess_active"); !ok {
		t.Errorf("active session should remain valid after cleanup")
	}
	if _, ok := GetUserFromSession("sess_orphan"); ok {
		t.Errorf("orphan session should have been removed")
	}
}

func TestCleanupOrphanFilesAndQRs(t *testing.T) {
	tempDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	hostDir := filepath.Join("wwwfiles", "host_file")
	qrDir := filepath.Join("wwwfiles", "assets", "space_qr")
	if err := os.MkdirAll(hostDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(qrDir, 0755); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	oldTime := now.Add(-2 * time.Hour)

	types.SpacesMu.Lock()
	origSpaces := *types.GetInstance_spaces()
	*types.GetInstance_spaces() = types.Spaces{{Sp_id: "live1", Sp_lastupdate: now}}
	types.SpacesMu.Unlock()
	defer func() {
		types.SpacesMu.Lock()
		*types.GetInstance_spaces() = origSpaces
		types.SpacesMu.Unlock()
	}()

	writeWithTime := func(path string, mod time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}

	liveFile := filepath.Join(hostDir, "live1.pdf")
	orphanFile := filepath.Join(hostDir, "dead9.bin")
	freshTmp := filepath.Join(hostDir, "upload-fresh.tmp")
	staleTmp := filepath.Join(hostDir, "upload-stale.tmp")
	liveQR := filepath.Join(qrDir, "live1.png")
	orphanQR := filepath.Join(qrDir, "dead9.png")

	writeWithTime(liveFile, oldTime)
	writeWithTime(orphanFile, oldTime)
	writeWithTime(freshTmp, now)
	writeWithTime(staleTmp, oldTime)
	writeWithTime(liveQR, oldTime)
	writeWithTime(orphanQR, oldTime)

	removed := CleanupOrphanFiles(now, false)
	if removed != 3 {
		t.Fatalf("expected 3 orphaned artifacts removed (dead9.bin, upload-stale.tmp, dead9.png), got %d", removed)
	}
	for _, shouldExist := range []string{liveFile, freshTmp, liveQR} {
		if _, err := os.Stat(shouldExist); err != nil {
			t.Errorf("expected %s to remain, got err: %v", shouldExist, err)
		}
	}
	for _, shouldBeGone := range []string{orphanFile, staleTmp, orphanQR} {
		if _, err := os.Stat(shouldBeGone); !os.IsNotExist(err) {
			t.Errorf("expected %s to be deleted", shouldBeGone)
		}
	}
}
