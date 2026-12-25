package service

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"cciicc/storage"
	"cciicc/types"
)

var persistenceEnabled atomic.Bool

func SetPersistenceEnabled(enabled bool) {
	persistenceEnabled.Store(enabled)
}

func SaveDatasIfEnabled() {
	if persistenceEnabled.Load() {
		SaveDatas()
	}
}

func SaveDatas() {
	fmt.Println("데이터 저장 시작")

	types.UsersMu.RLock()
	users := types.GetInstance_users()
	user_encoded, err := json.Marshal(users)
	types.UsersMu.RUnlock()
	ErrHandler(err, "user_encoded")
	if err == nil {
		ErrHandler(storage.WriteFileAtomic("ub_users.data", user_encoded, 0600), "save ub_users.data")
	}

	types.SpacesMu.RLock()
	spaces := types.GetInstance_spaces()
	spaces_encoded, err := json.Marshal(spaces)
	types.SpacesMu.RUnlock()
	ErrHandler(err, "spaces_encoded")
	if err == nil {
		ErrHandler(storage.WriteFileAtomic("ub_spaces.data", spaces_encoded, 0600), "save ub_spaces.data")
	}

	fmt.Println("데이터 저장 완료")
}

func ClearDatas() {
	types.SpacesMu.Lock()
	spaces := types.GetInstance_spaces()
	*spaces = nil
	types.SpacesMu.Unlock()

	types.UsersMu.Lock()
	users := types.GetInstance_users()
	*users = nil
	types.UsersMu.Unlock()

	fmt.Println("spaces, users 데이터 삭제 완료")
	fmt.Println("wwwfiles/assets/space_qr/* 삭제 시작")
	delete_err := storage.DeleteAll_space_qr()
	CriticalErr(delete_err, "storage.DeleteAll_space_qr()")
	fmt.Println("space_qr 삭제 성공, space_qr 폴더 재생성")
	mkdir_err := storage.MakeDir_space_qr()
	CriticalErr(mkdir_err, "storage.MakeDir_space_qr()")
	fmt.Println("space_qr 폴더 재생성 성공")
}

func RegularSave() {
	for {
		time.Sleep(time.Hour * 1)
		SaveDatas()
	}
}
