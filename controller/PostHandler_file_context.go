package controller

import (
	"net/http"
	"strconv"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_file_context(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		WriteJSONError(w, http.StatusForbidden, "user is not host")
		return
	}

	pageNumStr := r.FormValue("file_context")
	pageNum, err := strconv.Atoi(pageNumStr)
	if err != nil || pageNum < 1 || pageNum > 100000 {
		WriteJSONError(w, http.StatusBadRequest, "invalid page number")
		return
	}

	var fileStatus types.Sp_file_status
	err = service.UpdateSpace(user.User_related_spaceid, func(space *types.Space) error {
		space.Sp_file_context = pageNum
		fileStatus = space.Sp_file_status
		return nil
	})
	if err != nil {
		WriteJSONError(w, http.StatusNotFound, "cannot find space")
		return
	}

	wsPayload := types.New_Sp_ws_type_file_context(fileStatus, strconv.Itoa(pageNum))
	if err := types.GetInstance_ws_hub().BroadcastJSON(user.User_related_spaceid, wsPayload); err != nil {
		service.ErrHandler(err, "posthandler file context json")
	}

	WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"file_context": pageNum,
	})
}
