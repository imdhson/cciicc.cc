package types

import (
	"fmt"
	"sync"
	"time"
)

type User struct {
	User_name            string    `json:"User_name"`
	User_sessionkey      string    `json:"User_sessionkey"`
	User_isHost          bool      `json:"User_isHost"`
	User_related_spaceid string    `json:"User_related_spaceid"`
	User_created_at      time.Time `json:"User_created_at,omitempty"`
	User_last_active     time.Time `json:"User_last_active,omitempty"`
}
type Users []User

var (
	users   *Users
	UsersMu sync.RWMutex
)

func GetInstance_users() *Users {
	if users == nil {
		users = &Users{}
	}
	return users
}

// Remove_user deletes element at idx. Callers must hold UsersMu.Lock().
func (users *Users) Remove_user(idx int) {
	if idx < 0 || idx >= len(*users) {
		return
	}
	fmt.Println("삭제중 user", idx)
	*users = append((*users)[:idx], (*users)[idx+1:]...)
}
