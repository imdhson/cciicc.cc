package service

import "cciicc/types"

func UserRegist(user types.User) bool {
	types.UsersMu.Lock()
	defer types.UsersMu.Unlock()

	users := types.GetInstance_users()
	*users = append(*users, user)
	return true
}
