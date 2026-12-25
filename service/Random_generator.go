package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"

	"cciicc/types"
)

var generateRandomBytes = func(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

var cryptoRandIntn = func(max int64) int {
	n, err := rand.Int(rand.Reader, big.NewInt(max))
	if err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	return int(n.Int64())
}

// randomSpaceIDLocked generates a unique space ID. Caller must hold SpacesMu (RLock or Lock).
func randomSpaceIDLocked(spacesSlice types.Spaces) string {
	for attempts := 0; attempts < 5000; attempts++ {
		rand_int := cryptoRandIntn(999)
		rand_char := string(rune(cryptoRandIntn(26) + 97))
		space_id := rand_char + strconv.Itoa(rand_int)

		collision := false
		for i := len(spacesSlice) - 1; i >= 0; i-- {
			if space_id == spacesSlice[i].Sp_id {
				collision = true
				break
			}
		}
		if !collision {
			return space_id
		}
	}
	// Fallback to longer random ID if short pool is saturated
	b, err := generateRandomBytes(4)
	if err != nil {
		return "s" + strconv.Itoa(cryptoRandIntn(999999))
	}
	return "s" + hex.EncodeToString(b)
}

func Random_space_id_generator() string {
	types.SpacesMu.RLock()
	defer types.SpacesMu.RUnlock()
	spaces := types.GetInstance_spaces()
	return randomSpaceIDLocked(*spaces)
}

func Random_sessionkey_generator(space_id string) string {
	types.UsersMu.RLock()
	defer types.UsersMu.RUnlock()

	users := types.GetInstance_users()
	usersSlice := *users
	var rand_sessionkey string
	valid := false
	for !valid {
		b, err := generateRandomBytes(16) // 16 bytes = 128 bits
		if err != nil {
			panic(fmt.Sprintf("crypto/rand failed to generate session key: %v", err))
		}

		rand_sessionkey = hex.EncodeToString(b)
		valid = true
		for i := len(usersSlice) - 1; i >= 0; i-- {
			if rand_sessionkey == usersSlice[i].User_sessionkey {
				valid = false
				break
			}
		}
	}

	return rand_sessionkey
}
