package controller

import (
	"html/template"
	"net/http"
	"strings"

	"cciicc/service"
	"cciicc/types"

	"github.com/gorilla/csrf"
)

func GuestHandler(w http.ResponseWriter, r *http.Request, space_id string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl := GetTmplGuest()

	space_id = strings.ToLower(strings.TrimSpace(space_id))
	if space_id == "" {
		space_id = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("spaceId")))
	}

	errMsg := ""
	switch r.URL.Query().Get("err") {
	case "notfound":
		errMsg = "존재하지 않거나 이미 종료된 Space ID입니다. 코드를 다시 확인해주세요."
	case "pin":
		errMsg = "입장 비밀번호(PIN)가 올바르지 않습니다."
	case "rate":
		errMsg = "입장 시도가 너무 많습니다. 잠시 후 다시 시도해주세요."
	}

	spaceFound := false
	spaceName := ""
	hasPin := false
	alreadyJoined := false

	if space_id != "" {
		if sp, ok := service.GetSpaceSnapshot(space_id); ok {
			spaceFound = true
			spaceName = sp.Sp_name
			hasPin = sp.Sp_has_pin
			if user, ok := RequireSession(r); ok && user.User_related_spaceid == space_id {
				alreadyJoined = true
			}
		} else if errMsg == "" {
			errMsg = "해당 Space ID를 찾을 수 없거나 이미 종료되었습니다."
		}
	}

	type Data struct {
		Sp_id                string
		Sp_name              string
		Space_found          bool
		Has_pin              bool
		Already_joined       bool
		Error_message        string
		Service_name         string
		Guest_detail         string
		Guest_spaceid        string
		Guest_spaceid_input  string
		Guest_username       string
		Guest_username_input string
		Guest_form_button    string
		Footer_terms         string
		CsrfField            template.HTML
	}

	data := Data{
		Sp_id:                space_id,
		Sp_name:              spaceName,
		Space_found:          spaceFound,
		Has_pin:              hasPin,
		Already_joined:       alreadyJoined,
		Error_message:        errMsg,
		Service_name:         types.SERVICE_NAME,
		Guest_detail:         types.GUEST_DETAIL,
		Guest_spaceid:        types.GUEST_SPACEID,
		Guest_spaceid_input:  types.GUEST_SPACEID_INPUT + service.Random_space_id_generator(),
		Guest_username:       types.GUEST_USERNAME,
		Guest_username_input: types.GUEST_USERNAME_INPUT,
		Guest_form_button:    types.GUEST_FORM_BUTTON,
		Footer_terms:         types.FOOTER_TERMS,
		CsrfField:            csrf.TemplateField(r),
	}
	_ = tmpl.Execute(w, data)
}
