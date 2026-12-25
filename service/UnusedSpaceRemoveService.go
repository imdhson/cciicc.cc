package service

import (
	"log"
	"os"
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

func UnusedSpaceRemoveService() {
	const checkInterval = 10 * time.Minute
	for {
		var expiredIDs []string

		types.SpacesMu.RLock()
		spaces := types.GetInstance_spaces()
		now := time.Now()
		for i := len(*spaces) - 1; i >= 0; i-- {
			v := (*spaces)[i]
			expireAt := v.Sp_lastupdate.Add(time.Hour * types.AUTOREMOVE_UNUSED_SPACE_HOURS)
			if now.After(expireAt) {
				expiredIDs = append(expiredIDs, v.Sp_id)
			}
		}
		types.SpacesMu.RUnlock()

		for _, rm_space_id := range expiredIDs {
			log.Println("사용되지 않는 space 삭제:", rm_space_id)
			DeleteSpace(rm_space_id, "유휴 시간이 지나 공간이 자동 종료되었습니다.")
		}

		time.Sleep(checkInterval)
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
