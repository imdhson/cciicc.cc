package service

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

const pinHashIterations = 10000

func derivePINHash(pin, salt string) string {
	data := []byte(salt + ":" + pin)
	sum := sha256.Sum256(data)
	for i := 1; i < pinHashIterations; i++ {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}

// HashPIN generates a random salt and iterated SHA-256 hash for an optional space PIN.
func HashPIN(pin string) (string, string, error) {
	pin = strings.TrimSpace(pin)
	if pin == "" {
		return "", "", nil
	}
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return "", "", err
	}
	salt := hex.EncodeToString(saltBytes)
	hash := derivePINHash(pin, salt)
	return hash, salt, nil
}

// VerifyPIN performs a constant-time PIN check against the stored hash and salt.
func VerifyPIN(pin, storedHash, salt string) bool {
	if storedHash == "" {
		return true
	}
	pin = strings.TrimSpace(pin)
	if pin == "" {
		return false
	}
	candidate := derivePINHash(pin, salt)
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(storedHash)) == 1
}
