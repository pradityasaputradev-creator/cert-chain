package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash mengembalikan SHA-256 dalam bentuk hex.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
