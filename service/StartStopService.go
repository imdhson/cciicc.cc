package service

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"cciicc/storage"
	"cciicc/types"
)

func StopService() {
	log.Println("서버를 중지하는 중...")
	SaveDatas()
	os.Exit(0)
}

func LoadMessages() {
	data, err := os.ReadFile("messages.json")
	if err != nil {
		if !os.IsNotExist(err) {
			ErrHandler(err, "LoadMessages ReadFile")
		}
		return
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		ErrHandler(err, "LoadMessages Unmarshal")
		return
	}
	assign := func(key string, dst *string) {
		if v, ok := m[key]; ok && v != "" {
			*dst = v
		}
	}
	assign("SERVICE_NAME", &types.SERVICE_NAME)
	assign("SERVICE_DETAIL", &types.SERVICE_DETAIL)
	assign("FOOTER_TERMS", &types.FOOTER_TERMS)
	assign("MAIN_NEXT_UP", &types.MAIN_NEXT_UP)
	assign("MAIN_HOST", &types.MAIN_HOST)
	assign("MAIN_GUEST", &types.MAIN_GUEST)
	assign("HOST_DETAIL", &types.HOST_DETAIL)
	assign("HOST_SPACENAME", &types.HOST_SPACENAME)
	assign("HOST_SPACENAME_INPUT", &types.HOST_SPACENAME_INPUT)
	assign("HOST_USERNAME", &types.HOST_USERNAME)
	assign("HOST_USERNAME_INPUT", &types.HOST_USERNAME_INPUT)
	assign("HOST_FORM_BUTTON", &types.HOST_FORM_BUTTON)
	assign("GUEST_DETAIL", &types.GUEST_DETAIL)
	assign("GUEST_SPACEID", &types.GUEST_SPACEID)
	assign("GUEST_SPACEID_INPUT", &types.GUEST_SPACEID_INPUT)
	assign("GUEST_USERNAME", &types.GUEST_USERNAME)
	assign("GUEST_USERNAME_INPUT", &types.GUEST_USERNAME_INPUT)
	assign("GUEST_FORM_BUTTON", &types.GUEST_FORM_BUTTON)
	assign("CONTENT_VIEW_COUNT", &types.CONTENT_VIEW_COUNT)
	assign("CONTENT_ORDER", &types.CONTENT_ORDER)
	assign("CONTENT_SEND", &types.CONTENT_SEND)
	assign("ERROR_TITLE", &types.ERROR_TITLE)
	assign("ERROR_CONTENT", &types.ERROR_CONTENT)
	assign("ERROR_MAIN", &types.ERROR_MAIN)
}

func StartService() {
	Logger()
	LoadMessages()

	log.Println("이전에 저장된 데이터를 불러오는 중...")

	// users 불러오기
	if file_users, err := storage.OpenFile("ub_users.data"); err == nil {
		user_data, readErr := io.ReadAll(file_users)
		_ = file_users.Close()
		if readErr == nil && len(user_data) > 0 {
			types.UsersMu.Lock()
			users := types.GetInstance_users()
			unmarshalErr := json.Unmarshal(user_data, users)
			types.UsersMu.Unlock()
			if unmarshalErr == nil {
				log.Println("users 저장된 데이터 불러오기 성공.")
			} else {
				ErrHandler(unmarshalErr, "json.Unmarshal(user_data, users)")
			}
		}
	} else if !os.IsNotExist(err) {
		ErrHandler(err, "f_users_err OpenFile")
	}

	// spaces 불러오기
	if file_spaces, err := storage.OpenFile("ub_spaces.data"); err == nil {
		spaces_data, readErr := io.ReadAll(file_spaces)
		_ = file_spaces.Close()
		if readErr == nil && len(spaces_data) > 0 {
			types.SpacesMu.Lock()
			spaces := types.GetInstance_spaces()
			unmarshalErr := json.Unmarshal(spaces_data, spaces)
			types.SpacesMu.Unlock()
			if unmarshalErr == nil {
				log.Println("spaces 저장된 데이터 불러오기 성공.")
			} else {
				ErrHandler(unmarshalErr, "json.Unmarshal(spaces_data, spaces)")
			}
		}
	} else if !os.IsNotExist(err) {
		ErrHandler(err, "f_spaces_err OpenFile")
	}

	_ = storage.MakeDir_space_qr()
	_ = storage.MakeDir_host_file()

	// Clean up any orphaned temporary upload files left over from interrupted uploads
	if entries, err := os.ReadDir("wwwfiles/host_file"); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && len(entry.Name()) > 7 && entry.Name()[:7] == "upload-" {
				_ = os.Remove("wwwfiles/host_file/" + entry.Name())
			}
		}
	}

	go UnusedSpaceRemoveService()
	go RegularSave()
}

func DetectStopService() {
	signal_var := make(chan os.Signal, 1)
	signal.Notify(signal_var, syscall.SIGINT, syscall.SIGTERM)
	<-signal_var
	StopService()
}
