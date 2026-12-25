package controller

import (
	"fmt"

	"cciicc/service"
	"cciicc/types"
)

func CLI() {
	var t string
	for t != "stop" {
		fmt.Print("UFB > ")
		_, _ = fmt.Scanln(&t)
		switch t {
		case "stop", "exit", "quit":
			service.StopService()
		case "data", "test", "datas":
			fmt.Println("\033[2J")
			types.SpacesMu.RLock()
			spaces := types.GetInstance_spaces()
			fmt.Println("------spaces------")
			for _, v := range *spaces {
				fmt.Println(v.Sp_id + "|" + v.Sp_name)
			}
			types.SpacesMu.RUnlock()

			types.UsersMu.RLock()
			users := types.GetInstance_users()
			fmt.Println("------users------")
			for _, v := range *users {
				fmt.Println(v.User_name + "|" + v.User_sessionkey)
			}
			types.UsersMu.RUnlock()
			fmt.Println()
		case "clear":
			fmt.Println("\033[2J")
		case "cleardata":
			service.ClearDatas()
		case "spaces":
			types.SpacesMu.RLock()
			spaces := types.GetInstance_spaces()
			for _, v := range *spaces {
				fmt.Println(v.Sp_id + "|" + v.Sp_name)
			}
			types.SpacesMu.RUnlock()
		case "spaces_all":
			types.SpacesMu.RLock()
			spaces := types.GetInstance_spaces()
			for _, v := range *spaces {
				fmt.Println(v.PublicCopy())
			}
			types.SpacesMu.RUnlock()
		case "users_all":
			types.UsersMu.RLock()
			users := types.GetInstance_users()
			for _, v := range *users {
				fmt.Println(v)
			}
			types.UsersMu.RUnlock()
		case "users":
			types.UsersMu.RLock()
			users := types.GetInstance_users()
			for _, v := range *users {
				fmt.Println(v.User_name + "|" + v.User_sessionkey)
			}
			types.UsersMu.RUnlock()
		case "save", "savedata":
			service.SaveDatas()
		default:
			fmt.Println("invalid 명령어")
		}
	}
}
