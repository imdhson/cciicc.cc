package controller

import (
	"net/http"
	"time"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_text(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "호스트 권한이 필요합니다")
		return
	}

	if !service.UploadLimiter.Allow(user.User_sessionkey) {
		WriteJSONError(w, http.StatusTooManyRequests, "요청이 너무 많습니다. 잠시 후 다시 시도해주세요")
		return
	}

	title := TruncateRunes(r.FormValue("title"), types.MAX_TEXT_TITLE_RUNES)
	content := TruncateRunes(r.FormValue("content"), types.MAX_TEXT_CONTENT_RUNES)
	if content == "" {
		WriteJSONError(w, http.StatusBadRequest, "공유할 텍스트나 링크를 입력해주세요")
		return
	}

	version := time.Now().UnixNano()
	err := service.UpdateSpace(user.User_related_spaceid, func(space *types.Space) error {
		space.Sp_file_status = types.SP_FILESTATUS_TEXT
		space.Sp_text_title = title
		space.Sp_text_content = content
		space.Sp_file_version = version
		return nil
	})
	if err != nil {
		WriteJSONError(w, http.StatusNotFound, "space를 찾을 수 없습니다")
		return
	}

	wsPayload := types.New_Sp_ws_type_text_update(title, content, version)
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "PostHandler_text broadcast")
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"fileVersion": version,
	})
}
