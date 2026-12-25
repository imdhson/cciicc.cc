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
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func collectTrustedOrigins(extra string) []string {
	seen := make(map[string]bool)
	var origins []string
	for _, part := range strings.Split(extra, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// net/http.CrossOriginProtection.AddTrustedOrigin requires explicit scheme://host[:port]
		u, err := url.Parse(part)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			log.Printf("무시된 CSRF_TRUSTED_ORIGIN 값 (scheme://host 형식 필요): %q\n", part)
			continue
		}
		normalized := u.Scheme + "://" + u.Host
		if !seen[normalized] {
			seen[normalized] = true
			origins = append(origins, normalized)
		}
	}
	return origins
}

func buildSecurityHandler(mux http.Handler, trustedExtra string) http.Handler {
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Forbidden - cross-origin request rejected", http.StatusForbidden)
	}))

	trustedSet := make(map[string]bool)
	for _, origin := range collectTrustedOrigins(trustedExtra) {
		if err := cop.AddTrustedOrigin(origin); err != nil {
			log.Printf("AddTrustedOrigin 실패 (%s): %v\n", origin, err)
			continue
		}
		trustedSet[strings.ToLower(origin)] = true
	}

	csrfHandler := cop.Handler(mux)

	const cspHeader = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; font-src 'self' data: blob:; connect-src 'self' ws: wss:; worker-src 'self' blob:; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", cspHeader)

		reqSecure := controller.IsRequestSecure(r)
		if reqSecure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

			// Defense-in-depth for browsers without Sec-Fetch-Site: reject http:// Origin downgrades on HTTPS
			if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
				if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
					if u, err := url.Parse(origin); err != nil || !strings.EqualFold(u.Scheme, "https") {
						if !trustedSet[strings.ToLower(origin)] {
							http.Error(w, "Forbidden - insecure origin", http.StatusForbidden)
							return
						}
					}
				}
			}
		}

		csrfHandler.ServeHTTP(w, r)
	})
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

	secureHandler := buildSecurityHandler(mux, os.Getenv("CSRF_TRUSTED_ORIGIN"))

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
