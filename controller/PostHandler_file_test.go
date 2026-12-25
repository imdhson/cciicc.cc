package controller_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cciicc/controller"
	"cciicc/service"
	"cciicc/types"
)

func TestPostHandler_file_SecureUpload(t *testing.T) {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.pdf/../../../../etc/passwd.sh")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("test"))
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/space/addfile", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.AddCookie(&http.Cookie{
		Name:     "ub_session",
		Value:    "dummy_session",
		Expires:  time.Now().Add(time.Hour),
		HttpOnly: true,
	})

	w := httptest.NewRecorder()
	controller.PostHandler_file(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Expected status Forbidden for invalid session, got %v", w.Code)
	}
}

func TestPostHandler_file_MagicValidationAndInlineServe(t *testing.T) {
	tempDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join("wwwfiles", "host_file"), 0755)

	spaceID, err := service.Create_space_with_pin("Upload Test", "")
	if err != nil {
		t.Fatalf("Create_space_with_pin failed: %v", err)
	}
	defer service.DeleteSpace(spaceID, "")

	sessionKey := service.Random_sessionkey_generator(spaceID)
	service.UserRegist(types.User{
		User_name:            "Host",
		User_sessionkey:      sessionKey,
		User_isHost:          true,
		User_related_spaceid: spaceID,
	})

	// 1. Spoofed PNG (actually HTML) must be rejected with 400
	{
		body := new(bytes.Buffer)
		w := multipart.NewWriter(body)
		part, _ := w.CreateFormFile("file", "evil.png")
		_, _ = part.Write([]byte("<html><script>alert(1)</script></html>"))
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/space/addfile", body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: sessionKey})
		rr := httptest.NewRecorder()

		controller.PostHandler_file(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for spoofed PNG, got %d (%s)", rr.Code, rr.Body.String())
		}
	}

	// 2. Valid PNG must succeed and serve with image/png & inline Content-Disposition
	{
		pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13}
		body := new(bytes.Buffer)
		w := multipart.NewWriter(body)
		part, _ := w.CreateFormFile("file", "diagram.png")
		_, _ = part.Write(pngBytes)
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/space/addfile", body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: sessionKey})
		rr := httptest.NewRecorder()

		controller.PostHandler_file(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 for valid PNG, got %d (%s)", rr.Code, rr.Body.String())
		}

		var resp map[string]interface{}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || resp["success"] != true {
			t.Fatalf("expected success JSON, got %s", rr.Body.String())
		}

		// Fetch via SpaceFileHandler
		getReq := httptest.NewRequest(http.MethodGet, "/space/file", nil)
		getReq.AddCookie(&http.Cookie{Name: "ub_session", Value: sessionKey})
		getRR := httptest.NewRecorder()
		controller.SpaceFileHandler(getRR, getReq)

		if getRR.Code != http.StatusOK {
			t.Fatalf("SpaceFileHandler expected 200, got %d", getRR.Code)
		}
		if ct := getRR.Header().Get("Content-Type"); ct != "image/png" {
			t.Errorf("expected Content-Type image/png, got %q", ct)
		}
		if cd := getRR.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "inline;") {
			t.Errorf("expected inline Content-Disposition, got %q", cd)
		}
		if !bytes.Equal(getRR.Body.Bytes(), pngBytes) {
			t.Errorf("served bytes mismatch")
		}
	}

	// 3. Arbitrary extension (.html / .zip / .pptx) must upload as SP_FILESTATUS_DOWNLOAD and serve strictly as attachment + octet-stream
	{
		rawPayload := []byte("<html><script>alert('xss')</script></html>")
		body := new(bytes.Buffer)
		w := multipart.NewWriter(body)
		part, _ := w.CreateFormFile("file", "발표자료.html")
		_, _ = part.Write(rawPayload)
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/space/addfile", body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: sessionKey})
		rr := httptest.NewRecorder()

		controller.PostHandler_file(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 for arbitrary extension upload, got %d (%s)", rr.Code, rr.Body.String())
		}

		snap, ok := service.GetSpaceSnapshot(spaceID)
		if !ok || snap.Sp_file_status != types.SP_FILESTATUS_DOWNLOAD || snap.Sp_file_size != int64(len(rawPayload)) {
			t.Fatalf("unexpected download space state: %+v", snap)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/space/file", nil)
		getReq.AddCookie(&http.Cookie{Name: "ub_session", Value: sessionKey})
		getRR := httptest.NewRecorder()
		controller.SpaceFileHandler(getRR, getReq)

		if getRR.Code != http.StatusOK {
			t.Fatalf("SpaceFileHandler expected 200 for download file, got %d", getRR.Code)
		}
		if ct := getRR.Header().Get("Content-Type"); ct != "application/octet-stream" {
			t.Errorf("SECURITY FAILURE: expected application/octet-stream for generic .html file, got %q", ct)
		}
		if cd := getRR.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
			t.Errorf("SECURITY FAILURE: expected attachment Content-Disposition, got %q", cd)
		}
		if csp := getRR.Header().Get("Content-Security-Policy"); csp != "default-src 'none'; sandbox" {
			t.Errorf("SECURITY FAILURE: expected sandbox CSP on download file, got %q", csp)
		}
		if snap.Sp_file_sha256 == "" || len(snap.Sp_file_sha256) != 64 {
			t.Errorf("expected 64-char sha256 digest, got %q", snap.Sp_file_sha256)
		}
		if !bytes.Equal(getRR.Body.Bytes(), rawPayload) {
			t.Errorf("served download bytes mismatch")
		}
	}
}
