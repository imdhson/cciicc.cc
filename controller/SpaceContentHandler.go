package controller

import (
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strings"

	"cciicc/service"
	"cciicc/types"

	"github.com/gorilla/csrf"
)

type DataSpaceContent struct {
	Service_name  string
	Sp_id         string
	Sp_name       string
	Sp_view       int
	Sp_lastupdate string
	Sp_chats      []types.Sp_chat
	Sp_png_path   string
	User_name     string
	Is_host       bool
	Has_pin       bool
	Online_count  int
	Max_upload_mb int64

	Content_order      string
	Content_view_count string
	Content_send       string

	Footer_terms string
	CsrfToken    string
	BaseUrl      string
	BaseHost     string
}

func buildSpaceContentData(space types.Space, user types.User, r *http.Request, space_id string) DataSpaceContent {
	baseURLStr := strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")
	baseHost := ""
	if u, err := url.Parse(baseURLStr); err == nil && u.Host != "" {
		baseHost = u.Host
	} else {
		baseHost = baseURLStr
	}

	onlineCount := types.GetInstance_ws_hub().GetOnlineCount(space.Sp_id)
	if onlineCount < 1 {
		onlineCount = 1
	}

	return DataSpaceContent{
		Service_name:  types.SERVICE_NAME,
		User_name:     user.User_name,
		Is_host:       user.User_isHost,
		Has_pin:       space.Sp_has_pin,
		Online_count:  onlineCount,
		Max_upload_mb: MaxUploadMB(),
		Sp_id:         space.Sp_id,
		Sp_name:       space.Sp_name,
		Sp_view:       space.Sp_view,
		Sp_lastupdate: space.Sp_lastupdate.String(),
		Sp_chats:      space.Sp_chats,
		Sp_png_path:   "/assets/space_qr/" + space_id + ".png",

		Content_view_count: types.CONTENT_VIEW_COUNT,
		Content_order:      types.CONTENT_ORDER,
		Content_send:       types.CONTENT_SEND,

		Footer_terms: types.FOOTER_TERMS,
		CsrfToken:    csrf.Token(r),
		BaseUrl:      baseURLStr,
		BaseHost:     baseHost,
	}
}

func getUserForSpace(w http.ResponseWriter, r *http.Request, space_id string) (types.User, bool) {
	user, ok := RequireSession(r)
	if !ok || user.User_related_spaceid != space_id {
		http.Redirect(w, r, "/guest/"+space_id, http.StatusFound)
		return types.User{}, false
	}
	return user, true
}

func getSpaceTemplate(user types.User) *template.Template {
	if user.User_isHost {
		return GetTmplContentHost()
	}
	return GetTmplContentGuest()
}

func SpaceContentHandler(w http.ResponseWriter, r *http.Request, space_id string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	user, ok := getUserForSpace(w, r, space_id)
	if !ok {
		return
	}

	tmpl := getSpaceTemplate(user)

	space, exists := service.IncrementSpaceView(user.User_related_spaceid)
	if !exists {
		ClearSessionCookie(w, r)
		http.Redirect(w, r, "/guest/"+space_id+"?err=notfound", http.StatusFound)
		return
	}

	data := buildSpaceContentData(space, user, r, space_id)
	_ = tmpl.Execute(w, data)
}
