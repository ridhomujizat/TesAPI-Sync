// Package security contains credential generation and secret-safe validation.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// NewToken creates a high-entropy URL-safe credential.
func NewToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("read random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

// TokenHash returns the non-reversible database representation of a token.
func TokenHash(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}
