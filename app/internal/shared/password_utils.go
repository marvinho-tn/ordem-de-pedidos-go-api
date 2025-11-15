package shared

import (
	"crypto/sha256"
	"fmt"
)

func IsValidPassword(password string) bool {
	return len(password) >= 6
}

func HashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", hash)
}
