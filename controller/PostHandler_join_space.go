package controller

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"cciicc/service"
	"cciicc/types"
)

func PostHandler_join_space(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !service.JoinSpaceLimiter.Allow(service.GetIP(r)) {
		http.Redirect(w, r, "/guest?err=rate", http.StatusFound)
		return
	}

	formSpaceID := strings.ToLower(TruncateRunes(r.FormValue("spaceId"), 32))
	formUserName := TruncateRunes(r.FormValue("userName"), types.MAX_USERNAME_RUNES)
	formPin := TruncateRunes(r.FormValue("spacePin"), types.MAX_PIN_RUNES)

	if formUserName == "" {
		formUserName = types.WHEN_USERNAME_EMPTY + service.Random_space_id_generator()
	}

	if formSpaceID == "" {
		http.Redirect(w, r, "/guest?err=notfound", http.StatusFound)
		return
	}

	exists, hasPin, pinValid := service.CheckSpacePin(formSpaceID, formPin)
	if !exists {
		http.Redirect(w, r, "/guest?err=notfound&spaceId="+url.QueryEscape(formSpaceID), http.StatusFound)
		return
	}
	if hasPin && !pinValid {
		http.Redirect(w, r, "/guest/"+url.PathEscape(formSpaceID)+"?err=pin", http.StatusFound)
		return
	}

	sessionKey := service.Random_sessionkey_generator(formSpaceID)
	SetSessionCookie(w, r, sessionKey)

	now := time.Now()
	user := types.User{
		User_name:            formUserName,
		User_sessionkey:      sessionKey,
		User_isHost:          false,
		User_related_spaceid: formSpaceID,
		User_created_at:      now,
		User_last_active:     now,
	}

	if service.UserRegist(user) {
		http.Redirect(w, r, "/space/"+formSpaceID, http.StatusFound)
	} else {
		http.Redirect(w, r, "/error", http.StatusFound)
	}
}
