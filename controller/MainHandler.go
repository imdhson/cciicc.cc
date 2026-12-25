package controller

import (
	"net/http"

	"cciicc/service"
	"cciicc/types"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl := GetTmplMain()

	type Data struct {
		Service_name    string
		Service_detail  string
		Footer_terms    string
		Main_next_up    string
		Main_if_next_up bool
		Main_host       string
		Main_guest      string
		Resume_space_id string
		Resume_name     string
		Resume_is_host  bool
	}
	data := Data{
		Service_name:    types.SERVICE_NAME,
		Service_detail:  types.SERVICE_DETAIL,
		Footer_terms:    types.FOOTER_TERMS,
		Main_next_up:    types.MAIN_NEXT_UP,
		Main_if_next_up: false,
		Main_host:       types.MAIN_HOST,
		Main_guest:      types.MAIN_GUEST,
	}

	if user, ok := RequireSession(r); ok {
		if sp, exists := service.GetSpaceSnapshot(user.User_related_spaceid); exists {
			data.Main_if_next_up = true
			data.Resume_space_id = sp.Sp_id
			data.Resume_name = sp.Sp_name
			data.Resume_is_host = user.User_isHost
		}
	}
	_ = tmpl.Execute(w, data)
}
