package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"cciicc/controller"
	"cciicc/service"

	"github.com/gorilla/csrf"
	"github.com/gorilla/securecookie"
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func collectTrustedOrigins(baseURL, extra string) []string {
	seen := make(map[string]bool)
	var origins []string
	add := func(host string) {
		host = strings.TrimSpace(host)
		if host == "" || seen[host] {
			return
		}
		seen[host] = true
		origins = append(origins, host)
	}

	if u, err := url.Parse(baseURL); err == nil && u.Host != "" {
		add(u.Host)
	}
	for _, part := range strings.Split(extra, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "://") {
			if u, err := url.Parse(part); err == nil && u.Host != "" {
				add(u.Host)
				continue
			}
		}
		add(part)
	}
	return origins
}

func main() {
	baseURL := strings.TrimSpace(os.Getenv("BASE_URL"))
	if baseURL == "" {
		log.Fatal("BASE_URL environment variable is not set. Please set it to the base URL of the server (e.g., http://localhost:8000).")
	}

	service.StartService()
	go service.DetectStopService()

	mux := http.NewServeMux()
	mux.HandleFunc("/", controller.URLHandler)

	port := getEnv("PORT", "80")
	sslPort := getEnv("SSL_PORT", "443")
	enableTLS := getEnv("ENABLE_TLS", "false")
	tlsCert := getEnv("TLS_CERT", "certkey")
	tlsKey := getEnv("TLS_KEY", "key")

	var csrfAuthKey []byte
	if key := os.Getenv("CSRF_AUTH_KEY"); len(key) == 32 {
		csrfAuthKey = []byte(key)
	} else {
		if keyData, err := os.ReadFile(".csrf_key"); err == nil && len(keyData) == 32 {
			csrfAuthKey = keyData
		} else {
			csrfAuthKey = securecookie.GenerateRandomKey(32)
			_ = os.WriteFile(".csrf_key", csrfAuthKey, 0600)
		}
	}

	isHTTPS := enableTLS == "true" || strings.HasPrefix(strings.ToLower(baseURL), "https://")

	csrfOpts := []csrf.Option{
		csrf.Secure(isHTTPS),
		csrf.Path("/"),
		csrf.SameSite(csrf.SameSiteLaxMode),
	}

	if trustedOrigins := collectTrustedOrigins(baseURL, os.Getenv("CSRF_TRUSTED_ORIGIN")); len(trustedOrigins) > 0 {
		csrfOpts = append(csrfOpts, csrf.TrustedOrigins(trustedOrigins))
	}

	CSRF := csrf.Protect(csrfAuthKey, csrfOpts...)
	csrfHandler := CSRF(mux)

	const cspHeader = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; font-src 'self' data: blob:; connect-src 'self' ws: wss:; worker-src 'self' blob:; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

	// Security Headers & Plaintext-Dev Middleware
	secureHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", cspHeader)

		reqSecure := controller.IsRequestSecure(r)
		if reqSecure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		} else {
			// Signal plaintext HTTP to gorilla/csrf for local non-TLS development
			r = csrf.PlaintextHTTPRequest(r)
		}

		csrfHandler.ServeHTTP(w, r)
	})

	if enableTLS == "true" {
		go func() {
			log.Println("TLS 서버 시작: 포트 " + sslPort + "에서 요청을 기다리는 중...")
			tlsSrv := &http.Server{
				Addr:              ":" + sslPort,
				Handler:           secureHandler,
				ReadHeaderTimeout: 10 * time.Second,
				IdleTimeout:       120 * time.Second,
			}
			if err := tlsSrv.ListenAndServeTLS(tlsCert, tlsKey); err != nil {
				log.Printf("TLS 서버 에러: %v\n", err)
			}
		}()
	}

	log.Println("HTTP 서버 시작: 포트 " + port + "에서 요청을 기다리는 중...")
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           secureHandler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	err := srv.ListenAndServe()
	service.CriticalErr(err, "http.ListenAndServe")
}
