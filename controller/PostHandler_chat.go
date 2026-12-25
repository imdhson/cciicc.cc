package controller

import (
	"net/http"
	"time"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "세션이 유효하지 않습니다")
		return
	}

	if !service.ChatLimiter.Allow(user.User_sessionkey) {
		WriteJSONError(w, http.StatusTooManyRequests, "채팅 전송이 너무 빠릅니다")
		return
	}

	formChat := TruncateRunes(r.FormValue("chat"), types.MAX_CHAT_RUNES)
	if formChat == "" {
		WriteJSONError(w, http.StatusBadRequest, "메시지를 입력해주세요")
		return
	}

	spChat := &types.Sp_chat{
		Sp_c_content:   formChat,
		Sp_c_guestname: user.User_name,
		Sp_c_is_host:   user.User_isHost,
		Sp_c_timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	if !service.AddChatFrom_space_id(user.User_related_spaceid, spChat) {
		WriteJSONError(w, http.StatusNotFound, "space를 찾을 수 없습니다")
		return
	}

	wsPayload := types.New_Sp_ws_type_chat_full(*spChat)
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "posthandler chat json")
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"chat":    spChat,
	})
}
