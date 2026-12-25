package controller

import (
	"html/template"
	"net/http"

	"cciicc/types"

	"github.com/gorilla/csrf"
)

type DataHost struct {
}

func HostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl := GetTmplHost()

	errMsg := ""
	switch r.URL.Query().Get("err") {
	case "rate":
		errMsg = "요청이 너무 많습니다. 잠시 후 다시 시도해주세요."
	case "limit":
		errMsg = "현재 생성 가능한 공간 수에 도달했습니다. 잠시 후 다시 시도해주세요."
	}

	type Data struct {
		Service_name         string
		Host_detail          string
		Host_spacename       string
		Host_username        string
		Host_spacename_input string
		Host_username_input  string
		Host_form_button     string
		Error_message        string
		Footer_terms         string
		CsrfField            template.HTML
	}
	data := Data{
		Service_name:         types.SERVICE_NAME,
		Host_detail:          types.HOST_DETAIL,
		Host_spacename:       types.HOST_SPACENAME,
		Host_username:        types.HOST_USERNAME,
		Host_spacename_input: types.HOST_SPACENAME_INPUT,
		Host_username_input:  types.HOST_USERNAME_INPUT,
		Host_form_button:     types.HOST_FORM_BUTTON,
		Error_message:        errMsg,
		Footer_terms:         types.FOOTER_TERMS,
		CsrfField:            csrf.TemplateField(r),
	}
	_ = tmpl.Execute(w, data)
}
