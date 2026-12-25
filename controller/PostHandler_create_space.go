package controller

import (
	"net/http"
	"time"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_create_space(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !service.CreateSpaceLimiter.Allow(service.GetIP(r)) {
		http.Redirect(w, r, "/host?err=rate", http.StatusFound)
		return
	}

	formSpaceName := TruncateRunes(r.FormValue("spaceName"), types.MAX_SPACENAME_RUNES)
	formUserName := TruncateRunes(r.FormValue("userName"), types.MAX_USERNAME_RUNES)
	formPin := TruncateRunes(r.FormValue("spacePin"), types.MAX_PIN_RUNES)

	if formSpaceName == "" {
		formSpaceName = types.WHEN_SPACENAME_EMPTY
	}
	if formUserName == "" {
		formUserName = types.WHEN_USERNAME_EMPTY + service.Random_space_id_generator()
	}

	spaceID, err := service.Create_space_with_pin(formSpaceName, formPin)
	if err != nil || spaceID == "" {
		http.Redirect(w, r, "/host?err=limit", http.StatusFound)
		return
	}

	sessionKey := service.Random_sessionkey_generator(spaceID)
	SetSessionCookie(w, r, sessionKey)

	now := time.Now()
	user := types.User{
		User_name:            formUserName,
		User_sessionkey:      sessionKey,
		User_isHost:          true,
		User_related_spaceid: spaceID,
		User_created_at:      now,
		User_last_active:     now,
	}
	if service.UserRegist(user) {
		service.GenerateQRPNG(spaceID)
		http.Redirect(w, r, "/space/"+spaceID, http.StatusFound)
	} else {
		http.Redirect(w, r, "/error", http.StatusFound)
	}
}
