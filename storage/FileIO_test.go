package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDeleteSpaceHostFile(t *testing.T) {
	// Run inside an isolated temp directory so tests never clobber workspace wwwfiles
	tempDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get wd: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to chdir: %v", err)
	}

	baseDir := "wwwfiles/host_file"
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		t.Fatalf("Failed to create base directory: %v", err)
	}

	t.Run("Successfully deletes matching files", func(t *testing.T) {
		spaceID := "testspace"

		matchingFile := filepath.Join(baseDir, spaceID+".txt")
		if err := os.WriteFile(matchingFile, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create matching file: %v", err)
		}

		nonMatchingFile := filepath.Join(baseDir, "otherspace.txt")
		if err := os.WriteFile(nonMatchingFile, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create non-matching file: %v", err)
		}

		if err := Delete_space_host_file(spaceID); err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if _, err := os.Stat(matchingFile); !os.IsNotExist(err) {
			t.Errorf("Expected matching file to be deleted, but it still exists")
		}
		if _, err := os.Stat(nonMatchingFile); os.IsNotExist(err) {
			t.Errorf("Expected non-matching file to exist, but it was deleted")
		}
	})

	t.Run("Returns error when walk fails", func(t *testing.T) {
		if err := os.Rename("wwwfiles", "wwwfiles_temp"); err != nil {
			t.Fatalf("Failed to rename wwwfiles: %v", err)
		}
		defer func() { _ = os.Rename("wwwfiles_temp", "wwwfiles") }()

		if err := Delete_space_host_file("testspace"); err == nil {
			t.Errorf("Expected an error when directory doesn't exist")
		}
	})

	t.Run("Returns error when file deletion fails", func(t *testing.T) {
		spaceID := "testspace_error"
		matchingFile := filepath.Join(baseDir, spaceID+".txt")
		if err := os.WriteFile(matchingFile, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create matching file: %v", err)
		}

		if runtime.GOOS == "windows" {
			// On Windows, POSIX chmod 0555 on a directory does not block deletion; holding an open file handle does.
			f, err := os.Open(matchingFile)
			if err != nil {
				t.Fatalf("Failed to open matching file: %v", err)
			}
			defer f.Close()
			if err := Delete_space_host_file(spaceID); err == nil {
				t.Errorf("Expected an error when file is locked open on Windows")
			}
			return
		}

		if err := os.Chmod(baseDir, 0555); err != nil {
			t.Fatalf("Failed to change directory permissions: %v", err)
		}
		defer func() { _ = os.Chmod(baseDir, 0755) }()

		if err := Delete_space_host_file(spaceID); err == nil {
			t.Errorf("Expected an error when file deletion is prevented")
		}
	})

	t.Run("Delete_space_qr removes exact QR PNG", func(t *testing.T) {
		if err := MakeDir_space_qr(); err != nil {
			t.Fatalf("MakeDir_space_qr failed: %v", err)
		}
		qrFile := filepath.Join("wwwfiles", "assets", "space_qr", "a123.png")
		if err := os.WriteFile(qrFile, []byte("png"), 0644); err != nil {
			t.Fatalf("Failed to write qr file: %v", err)
		}
		if err := Delete_space_qr("a123"); err != nil {
			t.Fatalf("Delete_space_qr failed: %v", err)
		}
		if _, err := os.Stat(qrFile); !os.IsNotExist(err) {
			t.Errorf("Expected QR file to be deleted")
		}
	})

	t.Run("WriteFileAtomic writes cleanly", func(t *testing.T) {
		target := filepath.Join(tempDir, "atomic.data")
		if err := WriteFileAtomic(target, []byte("hello"), 0600); err != nil {
			t.Fatalf("WriteFileAtomic failed: %v", err)
		}
		got, err := os.ReadFile(target)
		if err != nil || string(got) != "hello" {
			t.Fatalf("unexpected atomic content: %q (%v)", string(got), err)
		}
	})

	t.Run("HardenUploadedFile applies OS-specific hardening cleanly", func(t *testing.T) {
		target := filepath.Join(tempDir, "payload.bin")
		if err := os.WriteFile(target, []byte("payload"), 0644); err != nil {
			t.Fatalf("failed to write payload: %v", err)
		}
		if err := HardenUploadedFile(target); err != nil {
			t.Fatalf("HardenUploadedFile failed: %v", err)
		}
		if runtime.GOOS == "windows" {
			if ads, err := os.ReadFile(target + ":Zone.Identifier"); err == nil {
				if string(ads) != "[ZoneTransfer]\r\nZoneId=3\r\n" {
					t.Errorf("unexpected Zone.Identifier content: %q", string(ads))
				}
			}
		} else {
			info, err := os.Stat(target)
			if err != nil {
				t.Fatalf("stat failed: %v", err)
			}
			if info.Mode().Perm()&0111 != 0 {
				t.Errorf("expected non-executable permissions, got %o", info.Mode().Perm())
			}
		}
	})
}
