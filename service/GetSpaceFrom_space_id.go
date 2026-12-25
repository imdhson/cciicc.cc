package service

import (
	"errors"
	"time"

	"cciicc/types"
)

var ErrSpaceNotFound = errors.New("space not found")

// GetSpaceFrom_space_id returns a pointer to the space (kept for compatibility).
// Prefer GetSpaceSnapshot / UpdateSpace for race-free access.
func GetSpaceFrom_space_id(space_id string) (*types.Space, bool) {
	types.SpacesMu.RLock()
	defer types.SpacesMu.RUnlock()

	spaces := *types.GetInstance_spaces()
	for i := len(spaces) - 1; i >= 0; i-- {
		if space_id == spaces[i].Sp_id {
			return &spaces[i], true
		}
	}
	return nil, false
}

// GetSpaceSnapshot returns a thread-safe sanitized copy of a space.
func GetSpaceSnapshot(space_id string) (types.Space, bool) {
	types.SpacesMu.RLock()
	defer types.SpacesMu.RUnlock()

	spaces := *types.GetInstance_spaces()
	for i := len(spaces) - 1; i >= 0; i-- {
		if space_id == spaces[i].Sp_id {
			return spaces[i].PublicCopy(), true
		}
	}
	return types.Space{}, false
}

// CheckSpacePin verifies whether a space exists, whether it requires a PIN, and whether pin matches.
func CheckSpacePin(space_id, pin string) (exists bool, hasPin bool, pinValid bool) {
	types.SpacesMu.RLock()
	defer types.SpacesMu.RUnlock()

	spaces := *types.GetInstance_spaces()
	for i := len(spaces) - 1; i >= 0; i-- {
		if space_id == spaces[i].Sp_id {
			s := spaces[i]
			if !s.Sp_has_pin {
				return true, false, true
			}
			return true, true, VerifyPIN(pin, s.Sp_pin_hash, s.Sp_pin_salt)
		}
	}
	return false, false, false
}

// UpdateSpace executes fn on the matching space under write lock and refreshes Sp_lastupdate.
func UpdateSpace(space_id string, fn func(*types.Space) error) error {
	types.SpacesMu.Lock()
	defer types.SpacesMu.Unlock()

	spaces := types.GetInstance_spaces()
	slice := *spaces
	for i := len(slice) - 1; i >= 0; i-- {
		if slice[i].Sp_id == space_id {
			if err := fn(&slice[i]); err != nil {
				return err
			}
			slice[i].Sp_lastupdate = time.Now()
			*spaces = slice
			return nil
		}
	}
	return ErrSpaceNotFound
}

// IncrementSpaceView atomically increments Sp_view and returns a sanitized snapshot.
func IncrementSpaceView(space_id string) (types.Space, bool) {
	types.SpacesMu.Lock()
	defer types.SpacesMu.Unlock()

	spaces := types.GetInstance_spaces()
	slice := *spaces
	for i := len(slice) - 1; i >= 0; i-- {
		if slice[i].Sp_id == space_id {
			slice[i].Sp_view++
			slice[i].Sp_lastupdate = time.Now()
			*spaces = slice
			return slice[i].PublicCopy(), true
		}
	}
	return types.Space{}, false
}

// TouchSpace updates Sp_lastupdate to keep active spaces alive.
func TouchSpace(space_id string) bool {
	return UpdateSpace(space_id, func(_ *types.Space) error { return nil }) == nil
}
