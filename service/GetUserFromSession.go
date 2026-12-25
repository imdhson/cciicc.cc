package service

import (
	"cciicc/types"
)

func GetUserFromSession(session string) (types.User, bool) {
	if session == "" {
		return types.User{}, false
	}
	types.UsersMu.RLock()
	defer types.UsersMu.RUnlock()

	users := types.GetInstance_users()
	usersSlice := *users
	for i := len(usersSlice) - 1; i >= 0; i-- {
		if session == usersSlice[i].User_sessionkey {
			return usersSlice[i], true
		}
	}
	return types.User{}, false
}
