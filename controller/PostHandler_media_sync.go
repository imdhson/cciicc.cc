package controller

import (
	"math"
	"net/http"
	"strconv"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_media_sync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "user is not host")
		return
	}

	currentTime, err := strconv.ParseFloat(r.FormValue("currentTime"), 64)
	if err != nil || math.IsNaN(currentTime) || math.IsInf(currentTime, 0) || currentTime < 0 {
		WriteJSONError(w, http.StatusBadRequest, "invalid currentTime")
		return
	}
	isPaused, err := strconv.ParseBool(r.FormValue("isPaused"))
	if err != nil {
		WriteJSONError(w, http.StatusBadRequest, "invalid isPaused")
		return
	}

	err = service.UpdateSpace(user.User_related_spaceid, func(space *types.Space) error {
		space.Sp_media_time = currentTime
		space.Sp_media_paused = isPaused
		return nil
	})
	if err != nil {
		WriteJSONError(w, http.StatusNotFound, "space not found")
		return
	}

	wsPayload := types.New_Sp_ws_type_media_sync(currentTime, isPaused)
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "posthandler media sync json")
		WriteJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{"success": true})
}
