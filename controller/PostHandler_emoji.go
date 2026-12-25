package controller

import (
	"net/http"
	"strings"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_emoji(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "Invalid session")
		return
	}

	if !service.EmojiLimiter.Allow(user.User_sessionkey) {
		WriteJSONError(w, http.StatusTooManyRequests, "Too many reactions")
		return
	}

	emoji := strings.TrimSpace(r.FormValue("emoji"))
	if !types.AllowedEmojis[emoji] {
		WriteJSONError(w, http.StatusBadRequest, "Unsupported emoji")
		return
	}

	if !service.TouchSpace(user.User_related_spaceid) {
		WriteJSONError(w, http.StatusNotFound, "Space not found")
		return
	}

	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, types.New_Sp_ws_type_emoji(emoji)); err != nil {
		service.ErrHandler(err, "emoji json marshal error")
		WriteJSONError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{"success": true})
}
