package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestCollectTrustedOriginsRequiresScheme(t *testing.T) {
	got := collectTrustedOrigins("cciicc.cc, https://cciicc.cc, http://localhost:8080, https://cciicc.cc/, ftp://bad.example")
	want := []string{"https://cciicc.cc", "http://localhost:8080"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("collectTrustedOrigins() = %v, want %v", got, want)
	}
}

func TestCrossOriginProtectionMiddleware(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := buildSecurityHandler(okHandler, "")

	tests := []struct {
		name           string
		method         string
		secFetchSite   string
		origin         string
		forwardedProto string
		host           string
		wantCode       int
	}{
		{
			name:         "GET safe method always allowed",
			method:       http.MethodGet,
			secFetchSite: "cross-site",
			origin:       "https://evil.example",
			host:         "cciicc.cc",
			wantCode:     http.StatusOK,
		},
		{
			name:         "POST same-origin Sec-Fetch-Site allowed",
			method:       http.MethodPost,
			secFetchSite: "same-origin",
			origin:       "https://cciicc.cc",
			forwardedProto: "https",
			host:         "cciicc.cc",
			wantCode:     http.StatusOK,
		},
		{
			name:         "POST cross-site Sec-Fetch-Site rejected",
			method:       http.MethodPost,
			secFetchSite: "cross-site",
			origin:       "https://evil.example",
			forwardedProto: "https",
			host:         "cciicc.cc",
			wantCode:     http.StatusForbidden,
		},
		{
			name:           "POST http downgrade Origin on HTTPS rejected (CVE-2025-47909 defense)",
			method:         http.MethodPost,
			origin:         "http://cciicc.cc",
			forwardedProto: "https",
			host:           "cciicc.cc",
			wantCode:       http.StatusForbidden,
		},
		{
			name:           "POST cross-origin Origin without Sec-Fetch-Site rejected",
			method:         http.MethodPost,
			origin:         "https://evil.example",
			forwardedProto: "https",
			host:           "cciicc.cc",
			wantCode:       http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "https://"+tc.host+"/space/addcomment", nil)
			req.Host = tc.host
			if tc.secFetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.secFetchSite)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.forwardedProto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			}
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			if rr.Code != tc.wantCode {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantCode)
			}
			if rr.Header().Get("Content-Security-Policy") == "" {
				t.Errorf("missing CSP header")
			}
		})
	}
}
