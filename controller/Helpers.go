package controller

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cciicc/service"
	"cciicc/types"
)

func IsRequestSecure(r *http.Request) bool {
	if r != nil {
		if r.TLS != nil {
			return true
		}
		if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			return true
		}
	}
	if os.Getenv("ENABLE_TLS") == "true" {
		return true
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(os.Getenv("BASE_URL"))), "https://") {
		return true
	}
	return false
}

func WriteJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteJSONError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func RequireSession(r *http.Request) (types.User, bool) {
	session, err := r.Cookie("ub_session")
	if err != nil || session.Value == "" {
		return types.User{}, false
	}
	return service.GetUserFromSession(session.Value)
}

func RequireHostSession(r *http.Request) (types.User, bool) {
	user, ok := RequireSession(r)
	if !ok || !user.User_isHost {
		return types.User{}, false
	}
	return user, true
}

// RefreshSessionCookieIfNeeded extends the browser session cookie when an active
// session slides forward past the cookie refresh threshold.
func RefreshSessionCookieIfNeeded(w http.ResponseWriter, r *http.Request) {
	session, err := r.Cookie("ub_session")
	if err != nil || session.Value == "" {
		return
	}
	user, ok, shouldRefresh := service.TouchSessionForCookieRefresh(session.Value)
	if ok && shouldRefresh {
		SetSessionCookie(w, r, user.User_sessionkey)
	}
}

func SetSessionCookie(w http.ResponseWriter, r *http.Request, sessionKey string) {
	session := http.Cookie{
		Name:     "ub_session",
		Value:    sessionKey,
		Expires:  time.Now().Add(time.Hour * types.SESSION_EXPIRE_DURATION_HOURS),
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		HttpOnly: true,
		Secure:   IsRequestSecure(r),
	}
	http.SetCookie(w, &session)
}

func ClearSessionCookie(w http.ResponseWriter, r *http.Request) {
	session := http.Cookie{
		Name:     "ub_session",
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		HttpOnly: true,
		Secure:   IsRequestSecure(r),
	}
	http.SetCookie(w, &session)
}

func TruncateRunes(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func MaxUploadMB() int64 {
	if v := strings.TrimSpace(os.Getenv("MAX_UPLOAD_MB")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 1 && n <= 1024 {
			return n
		}
	}
	return types.DEFAULT_MAX_UPLOAD_MB
}

func MaxUploadBytes() int64 {
	return MaxUploadMB() << 20
}

func MaxTotalUploadBytes() int64 {
	if v := strings.TrimSpace(os.Getenv("MAX_TOTAL_UPLOAD_MB")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 100 && n <= 20480 {
			return n << 20
		}
	}
	return int64(types.DEFAULT_MAX_TOTAL_UPLOAD_MB) << 20
}

func AllowedOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if baseURL := strings.TrimSpace(os.Getenv("BASE_URL")); baseURL != "" {
		if bu, err := url.Parse(baseURL); err == nil && bu.Host != "" && strings.EqualFold(u.Host, bu.Host) {
			return true
		}
	}
	if extra := strings.TrimSpace(os.Getenv("CSRF_TRUSTED_ORIGIN")); extra != "" {
		for _, part := range strings.Split(extra, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if strings.Contains(part, "://") {
				if pu, err := url.Parse(part); err == nil && strings.EqualFold(u.Host, pu.Host) {
					return true
				}
			} else if strings.EqualFold(u.Host, part) {
				return true
			}
		}
	}
	return false
}
