package controller_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cciicc/controller"
)

func TestTermsAndPrivacyRoutes(t *testing.T) {
	tempDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join("wwwfiles", "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	sampleTerms := "<!DOCTYPE html><html lang=\"ko\"><body><h1>이용약관 및 개인정보 처리방침</h1></body></html>"
	if err := os.WriteFile(filepath.Join("wwwfiles", "assets", "terms.html"), []byte(sampleTerms), 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("GET /terms serves terms.html with 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://localhost/terms", nil)
		rr := httptest.NewRecorder()
		controller.URLHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 for /terms, got %d", rr.Code)
		}
		if !strings.Contains(rr.Header().Get("Content-Type"), "text/html") {
			t.Errorf("expected text/html Content-Type, got %q", rr.Header().Get("Content-Type"))
		}
		if !strings.Contains(rr.Body.String(), "이용약관 및 개인정보 처리방침") {
			t.Errorf("unexpected body for /terms: %q", rr.Body.String())
		}
	})

	t.Run("GET /privacy redirects 301 to /terms#privacy", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://localhost/privacy", nil)
		rr := httptest.NewRecorder()
		controller.URLHandler(rr, req)

		if rr.Code != http.StatusMovedPermanently {
			t.Fatalf("expected 301 for /privacy, got %d", rr.Code)
		}
		if loc := rr.Header().Get("Location"); loc != "/terms#privacy" {
			t.Errorf("expected Location /terms#privacy, got %q", loc)
		}
	})

	t.Run("GET /assets/terms.html redirects 301 to /terms", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://localhost/assets/terms.html", nil)
		rr := httptest.NewRecorder()
		controller.URLHandler(rr, req)

		if rr.Code != http.StatusMovedPermanently {
			t.Fatalf("expected 301 for /assets/terms.html, got %d", rr.Code)
		}
		if loc := rr.Header().Get("Location"); loc != "/terms" {
			t.Errorf("expected Location /terms, got %q", loc)
		}
	})
}
