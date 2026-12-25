package service

import (
	"time"

	"cciicc/types"
)

// SessionLastActive returns the most recent activity timestamp for a session,
// falling back to User_created_at for older persisted sessions.
func SessionLastActive(u types.User) time.Time {
	if !u.User_last_active.IsZero() {
		return u.User_last_active
	}
	return u.User_created_at
}

// IsSessionExpired reports whether a session has exceeded the sliding expiration window.
func IsSessionExpired(u types.User, now time.Time) bool {
	last := SessionLastActive(u)
	if last.IsZero() {
		return false
	}
	return now.Sub(last) > time.Hour*types.SESSION_EXPIRE_DURATION_HOURS
}

func GetUserFromSession(session string) (types.User, bool) {
	if session == "" {
		return types.User{}, false
	}

	now := time.Now()

	types.UsersMu.RLock()
	users := types.GetInstance_users()
	usersSlice := *users
	var foundUser types.User
	found := false
	needsSlide := false
	for i := len(usersSlice) - 1; i >= 0; i-- {
		if session == usersSlice[i].User_sessionkey {
			if IsSessionExpired(usersSlice[i], now) {
				types.UsersMu.RUnlock()
				return types.User{}, false
			}
			foundUser = usersSlice[i]
			found = true
			last := SessionLastActive(foundUser)
			if !last.IsZero() && now.Sub(last) >= time.Minute*types.SESSION_SLIDE_INTERVAL_MINUTES {
				needsSlide = true
			}
			break
		}
	}
	types.UsersMu.RUnlock()

	if !found {
		return types.User{}, false
	}

	if needsSlide {
		types.UsersMu.Lock()
		users = types.GetInstance_users()
		usersSlice = *users
		for i := len(usersSlice) - 1; i >= 0; i-- {
			if session == usersSlice[i].User_sessionkey {
				if IsSessionExpired(usersSlice[i], now) {
					types.UsersMu.Unlock()
					return types.User{}, false
				}
				usersSlice[i].User_last_active = now
				foundUser = usersSlice[i]
				break
			}
		}
		types.UsersMu.Unlock()
	}

	return foundUser, true
}

// TouchSessionForCookieRefresh validates the session, slides its activity timestamp if active,
// and reports whether the browser session cookie should also be renewed.
func TouchSessionForCookieRefresh(session string) (types.User, bool, bool) {
	if session == "" {
		return types.User{}, false, false
	}

	now := time.Now()
	types.UsersMu.Lock()
	defer types.UsersMu.Unlock()

	users := types.GetInstance_users()
	usersSlice := *users
	for i := len(usersSlice) - 1; i >= 0; i-- {
		if session == usersSlice[i].User_sessionkey {
			if IsSessionExpired(usersSlice[i], now) {
				return types.User{}, false, false
			}
			last := SessionLastActive(usersSlice[i])
			shouldRefresh := !last.IsZero() && now.Sub(last) >= time.Minute*types.SESSION_COOKIE_REFRESH_MINUTES
			if shouldRefresh || (!last.IsZero() && now.Sub(last) >= time.Minute*types.SESSION_SLIDE_INTERVAL_MINUTES) {
				usersSlice[i].User_last_active = now
			}
			return usersSlice[i], true, shouldRefresh
		}
	}
	return types.User{}, false, false
}
