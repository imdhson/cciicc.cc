package controller

import (
	"net/http"

	"cciicc/service"
)

func PostHandler_close_space(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "호스트 권한이 필요합니다")
		return
	}

	if service.DeleteSpace(user.User_related_spaceid, "호스트가 space를 종료했습니다.") {
		service.SaveDatasIfEnabled()
	}
	ClearSessionCookie(w, r)

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}
