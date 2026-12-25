package service

import (
	"errors"
	"time"

	"cciicc/types"
)

var ErrMaxSpacesReached = errors.New("maximum number of active spaces reached")

func Create_space(space_name string) string {
	id, err := Create_space_with_pin(space_name, "")
	if err != nil {
		return ""
	}
	return id
}

func Create_space_with_pin(space_name string, pin string) (string, error) {
	pinHash, pinSalt, err := HashPIN(pin)
	if err != nil {
		return "", err
	}

	types.SpacesMu.Lock()
	defer types.SpacesMu.Unlock()

	spaces := types.GetInstance_spaces()
	if len(*spaces) >= types.MAX_SPACES {
		return "", ErrMaxSpacesReached
	}

	space_id := randomSpaceIDLocked(*spaces)
	now := time.Now()
	space := types.Space{
		Sp_id:           space_id,
		Sp_name:         space_name,
		Sp_view:         0,
		Sp_lastupdate:   now,
		Sp_created_at:   now,
		Sp_chats:        []types.Sp_chat{},
		Sp_media_paused: true,
		Sp_has_pin:      pinHash != "",
		Sp_pin_hash:     pinHash,
		Sp_pin_salt:     pinSalt,
	}
	*spaces = append(*spaces, space)
	return space_id, nil
}
