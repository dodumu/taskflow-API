package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// NewSessionID generates a cryptographically random session identifier.
// This uses crypto/rand rather than math/rand: session IDs must be
// unguessable, and math/rand is a predictable, non-cryptographic
// generator — fine for shuffling a slice, unsafe for a security token.
func NewSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
