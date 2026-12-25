package controller

import (
	"net/http"

	"cciicc/service"
)

func SpaceHandler(w http.ResponseWriter, r *http.Request, space_id string) {
	if user, ok := RequireSession(r); ok {
		if _, exists := service.GetSpaceSnapshot(user.User_related_spaceid); exists {
			http.Redirect(w, r, "/space/"+user.User_related_spaceid, http.StatusFound)
			return
		}
	}
	http.Redirect(w, r, "/guest/"+space_id, http.StatusFound)
}
