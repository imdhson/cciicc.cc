package controller

import (
	"net/http"

	"cciicc/service"
	"cciicc/types"
)

func SpaceJSONHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := RequireSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "invalid session")
		return
	}

	space, exists := service.GetSpaceSnapshot(user.User_related_spaceid)
	if !exists {
		WriteJSONError(w, http.StatusNotFound, "space not found")
		return
	}

	onlineCount := types.GetInstance_ws_hub().GetOnlineCount(user.User_related_spaceid)
	WriteJSON(w, http.StatusOK, types.New_Sp_ws_type_init(space, onlineCount))
}
