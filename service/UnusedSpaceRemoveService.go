package service

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cciicc/storage"
	"cciicc/types"
)

// DeleteSpace removes a space, its QR code, uploaded files, associated users, and closes its WebSockets.
func DeleteSpace(space_id string, reason string) bool {
	types.SpacesMu.Lock()
	spaces := types.GetInstance_spaces()
	idx := -1
	for i := len(*spaces) - 1; i >= 0; i-- {
		if (*spaces)[i].Sp_id == space_id {
			idx = i
			break
		}
	}
	if idx == -1 {
		types.SpacesMu.Unlock()
		return false
	}
	spaces.Remove_space(idx)
	types.SpacesMu.Unlock()

	if err := storage.Delete_space_qr(space_id); err != nil && !os.IsNotExist(err) {
		ErrHandler(err, "DeleteSpace - QR 파일 삭제")
	}
	if err := storage.Delete_space_host_file(space_id); err != nil && !os.IsNotExist(err) {
		ErrHandler(err, "DeleteSpace - host_file 삭제")
	}

	Remove_users_related_space_id(space_id)

	ws_hub := types.GetInstance_ws_hub()
	if reason != "" {
		ws_hub.Ws_NotifyAndRemoveSpace(space_id, reason)
	} else {
		ws_hub.Ws_RemoveSpace(space_id)
	}
	return true
}

func activeSpaceIDSet() map[string]bool {
	types.SpacesMu.RLock()
	defer types.SpacesMu.RUnlock()

	spaces := types.GetInstance_spaces()
	active := make(map[string]bool, len(*spaces))
	for _, s := range *spaces {
		active[s.Sp_id] = true
	}
	return active
}

// CleanupStaleSessions removes expired sessions (>6h inactive) and orphan sessions
// whose associated space no longer exists.
func CleanupStaleSessions(now time.Time) int {
	activeSpaces := activeSpaceIDSet()

	types.UsersMu.Lock()
	defer types.UsersMu.Unlock()

	users := types.GetInstance_users()
	usersSlice := *users
	n := 0
	removed := 0
	for i := range usersSlice {
		u := usersSlice[i]
		if activeSpaces[u.User_related_spaceid] && !IsSessionExpired(u, now) {
			usersSlice[n] = u
			n++
		} else {
			removed++
		}
	}
	for i := n; i < len(usersSlice); i++ {
		usersSlice[i] = types.User{} // Prevent memory leak
	}
	*users = usersSlice[:n]
	return removed
}

// CleanupOrphanFiles deletes leftover uploaded files, temporary upload fragments,
// and QR PNGs that do not belong to any currently active space.
// When immediate is true (e.g. on server startup), grace periods are bypassed.
func CleanupOrphanFiles(now time.Time, immediate bool) int {
	activeSpaces := activeSpaceIDSet()
	grace := time.Second * types.ORPHAN_FILE_GRACE_PERIOD_SECONDS
	tmpMaxAge := time.Minute * types.ORPHAN_TMP_FILE_MAX_AGE_MINUTES
	if immediate {
		grace = 0
		tmpMaxAge = 0
	}

	removed := 0

	// 1. Clean orphaned files and stale temp uploads under wwwfiles/host_file
	hostDir := filepath.Join("wwwfiles", "host_file")
	if entries, err := os.ReadDir(hostDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			info, err := entry.Info()
			if err != nil {
				continue
			}
			age := now.Sub(info.ModTime())

			if strings.HasPrefix(name, "upload-") {
				if age >= tmpMaxAge {
					if os.Remove(filepath.Join(hostDir, name)) == nil {
						removed++
					}
				}
				continue
			}

			dotIdx := strings.IndexByte(name, '.')
			if dotIdx <= 0 {
				continue
			}
			spaceID := name[:dotIdx]
			if !activeSpaces[spaceID] && age >= grace {
				if os.Remove(filepath.Join(hostDir, name)) == nil {
					removed++
				}
			}
		}
	}

	// 2. Clean orphaned QR images under wwwfiles/assets/space_qr
	qrDir := filepath.Join("wwwfiles", "assets", "space_qr")
	if entries, err := os.ReadDir(qrDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".png") {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			spaceID := name[:len(name)-4]
			if !activeSpaces[spaceID] && now.Sub(info.ModTime()) >= grace {
				if os.Remove(filepath.Join(qrDir, name)) == nil {
					removed++
				}
			}
		}
	}

	return removed
}

// RunCleanupCycle purges expired idle spaces, stale/orphan sessions, and orphaned disk files,
// then immediately persists snapshots if any spaces or sessions were removed.
func RunCleanupCycle(now time.Time, immediateOrphans bool) {
	var expiredIDs []string

	types.SpacesMu.RLock()
	spaces := types.GetInstance_spaces()
	for i := len(*spaces) - 1; i >= 0; i-- {
		v := (*spaces)[i]
		expireAt := v.Sp_lastupdate.Add(time.Hour * types.AUTOREMOVE_UNUSED_SPACE_HOURS)
		if now.After(expireAt) {
			expiredIDs = append(expiredIDs, v.Sp_id)
		}
	}
	types.SpacesMu.RUnlock()

	deletedSpaces := 0
	for _, rm_space_id := range expiredIDs {
		log.Println("사용되지 않는 space 삭제:", rm_space_id)
		if DeleteSpace(rm_space_id, "유휴 시간이 지나 space가 자동 종료되었습니다.") {
			deletedSpaces++
		}
	}

	deletedSessions := CleanupStaleSessions(now)
	if deletedSessions > 0 {
		log.Printf("만료 또는 고아 세션 %d건 정리 완료", deletedSessions)
	}

	deletedFiles := CleanupOrphanFiles(now, immediateOrphans)
	if deletedFiles > 0 {
		log.Printf("고아 업로드 파일/QR %d건 정리 완료", deletedFiles)
	}

	if deletedSpaces > 0 || deletedSessions > 0 {
		SaveDatasIfEnabled()
	}
}

func UnusedSpaceRemoveService() {
	const checkInterval = 10 * time.Minute
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for range ticker.C {
		RunCleanupCycle(time.Now(), false)
	}
}

func Remove_users_related_space_id(space_id string) {
	types.UsersMu.Lock()
	defer types.UsersMu.Unlock()

	users := types.GetInstance_users()
	usersSlice := *users
	n := 0
	for i := range usersSlice {
		if usersSlice[i].User_related_spaceid != space_id {
			usersSlice[n] = usersSlice[i]
			n++
		} else {
			log.Println("사용되지 않는 space의 user 삭제중:", usersSlice[i].User_name)
		}
	}

	for i := n; i < len(usersSlice); i++ {
		usersSlice[i] = types.User{} // Prevent memory leak
	}
	*users = usersSlice[:n]
}
