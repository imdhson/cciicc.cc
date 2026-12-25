package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cciicc/controller"
	"cciicc/service"
	"cciicc/types"
)

func TestAssetsHandlerBlocksHostFileTraversal(t *testing.T) {
	tempDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	_ = os.MkdirAll(filepath.Join("wwwfiles", "assets", "error"), 0755)
	_ = os.MkdirAll(filepath.Join("wwwfiles", "host_file"), 0755)
	_ = os.WriteFile(filepath.Join("wwwfiles", "assets", "error", "index.html"), []byte("<html>Error</html>"), 0644)
	_ = os.WriteFile(filepath.Join("wwwfiles", "assets", "main.css"), []byte("body{color:teal;}"), 0644)
	_ = os.WriteFile(filepath.Join("wwwfiles", "host_file", "secret1.pdf"), []byte("PRIVATE_PDF_BYTES"), 0644)
	_ = os.WriteFile(filepath.Join("wwwfiles", "content_host.html"), []byte("RAW_TEMPLATE"), 0644)

	controller.ReloadTemplates()
	defer controller.ReloadTemplates()

	// Valid leading-slash /assets/main.css must return 200 with text/css
	{
		req := httptest.NewRequest(http.MethodGet, "http://localhost/assets/main.css", nil)
		rr := httptest.NewRecorder()
		controller.AssetsHanlder(rr, req, "/assets/main.css")
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 for /assets/main.css, got %d", rr.Code)
		}
		if !strings.Contains(rr.Header().Get("Content-Type"), "text/css") {
			t.Errorf("expected text/css Content-Type, got %q", rr.Header().Get("Content-Type"))
		}
		if rr.Body.String() != "body{color:teal;}" {
			t.Errorf("unexpected css body: %q", rr.Body.String())
		}
	}

	attacks := []string{
		"/assets/../host_file/secret1.pdf",
		"/assets/..\\host_file\\secret1.pdf",
		"host_file/secret1.pdf",
		"/assets/../content_host.html",
	}

	for _, attackPath := range attacks {
		req := httptest.NewRequest(http.MethodGet, "http://localhost"+strings.ReplaceAll(attackPath, "\\", "/"), nil)
		rr := httptest.NewRecorder()
		controller.AssetsHanlder(rr, req, attackPath)

		if strings.Contains(rr.Body.String(), "PRIVATE_PDF_BYTES") || strings.Contains(rr.Body.String(), "RAW_TEMPLATE") {
			t.Fatalf("SECURITY FAILURE: path %q exposed restricted file", attackPath)
		}
		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404 for %q, got %d", attackPath, rr.Code)
		}
	}
}

func TestFeatures_ChatTextEmojiExportPinAndClose(t *testing.T) {
	spaceID, err := service.Create_space_with_pin("강의실 A", "4321")
	if err != nil {
		t.Fatalf("create space with pin failed: %v", err)
	}
	defer service.DeleteSpace(spaceID, "")

	hostKey := service.Random_sessionkey_generator(spaceID)
	service.UserRegist(types.User{
		User_name:            "김호스트",
		User_sessionkey:      hostKey,
		User_isHost:          true,
		User_related_spaceid: spaceID,
	})

	// 1. SpaceJSONHandler must NOT leak Sp_pin_hash or Sp_pin_salt
	{
		req := httptest.NewRequest(http.MethodGet, "/space/json", nil)
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.SpaceJSONHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 from /space/json, got %d", rr.Code)
		}
		body := rr.Body.String()
		if strings.Contains(body, "Sp_pin_hash") || strings.Contains(body, "Sp_pin_salt") {
			t.Fatalf("SECURITY FAILURE: /space/json leaked PIN hash/salt: %s", body)
		}
		if !strings.Contains(body, `"Sp_has_pin":true`) {
			t.Errorf("expected Sp_has_pin true in /space/json, got %s", body)
		}
	}

	// 2. Chat returns 200 JSON (no 302 redirect) and does NOT double-escape '&' or quotes
	{
		form := url.Values{}
		form.Set("chat", "Q&A <test> 'hello'")
		req := httptest.NewRequest(http.MethodPost, "/space/addcomment", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.PostHandler_chat(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 from chat, got %d (%s)", rr.Code, rr.Body.String())
		}
		var resp struct {
			Success bool          `json:"success"`
			Chat    types.Sp_chat `json:"chat"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || !resp.Success {
			t.Fatalf("invalid chat response: %s", rr.Body.String())
		}
		if resp.Chat.Sp_c_content != "Q&A <test> 'hello'" {
			t.Errorf("chat content altered/double-escaped: %q", resp.Chat.Sp_c_content)
		}
		if !resp.Chat.Sp_c_is_host {
			t.Errorf("expected Sp_c_is_host=true for host message")
		}
	}

	// 3. Emoji validation blocks arbitrary text and allows valid emoji
	{
		badForm := url.Values{"emoji": {"<script>alert(1)</script>"}}
		req := httptest.NewRequest(http.MethodPost, "/space/addemoji", strings.NewReader(badForm.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.PostHandler_emoji(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for disallowed emoji, got %d", rr.Code)
		}

		goodForm := url.Values{"emoji": {"👍"}}
		req2 := httptest.NewRequest(http.MethodPost, "/space/addemoji", strings.NewReader(goodForm.Encode()))
		req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req2.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr2 := httptest.NewRecorder()
		controller.PostHandler_emoji(rr2, req2)
		if rr2.Code != http.StatusOK {
			t.Errorf("expected 200 for allowed emoji, got %d", rr2.Code)
		}
	}

	// 4. Text sharing updates space status to SP_FILESTATUS_TEXT
	{
		form := url.Values{
			"title":   {"오늘의 공지"},
			"content": {"참고 링크: https://cciicc.cc"},
		}
		req := httptest.NewRequest(http.MethodPost, "/space/addtext", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.PostHandler_text(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 from addtext, got %d", rr.Code)
		}

		snap, ok := service.GetSpaceSnapshot(spaceID)
		if !ok || snap.Sp_file_status != types.SP_FILESTATUS_TEXT || snap.Sp_text_title != "오늘의 공지" {
			t.Fatalf("unexpected space state after addtext: %+v", snap)
		}
	}

	// 5. Export Markdown & TXT & JSON
	for _, tc := range []struct {
		format      string
		wantContent string
	}{
		{"md", "# 강의실 A"},
		{"txt", "=== 강의실 A"},
		{"json", `"Sp_name": "강의실 A"`},
	} {
		req := httptest.NewRequest(http.MethodGet, "/space/export?format="+tc.format, nil)
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.ExportHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("export format=%s failed with %d", tc.format, rr.Code)
		}
		if !strings.Contains(rr.Body.String(), tc.wantContent) {
			t.Errorf("export format=%s missing %q; got:\n%s", tc.format, tc.wantContent, rr.Body.String())
		}
		if strings.Contains(rr.Body.String(), "Sp_pin_hash") {
			t.Errorf("export format=%s leaked Sp_pin_hash", tc.format)
		}
	}

	// 6. Close Space removes space and session
	{
		req := httptest.NewRequest(http.MethodPost, "/space/close", nil)
		req.AddCookie(&http.Cookie{Name: "ub_session", Value: hostKey})
		rr := httptest.NewRecorder()
		controller.PostHandler_close_space(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 from close, got %d", rr.Code)
		}
		if _, exists := service.GetSpaceSnapshot(spaceID); exists {
			t.Errorf("space still exists after PostHandler_close_space")
		}
	}
}
