// Package cursor encodes change positions as opaque URL-safe values.
package cursor

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
)

// Encode converts a sequence number to an opaque cursor.
func Encode(sequence int64) string {
	buffer := make([]byte, 8)
	binary.BigEndian.PutUint64(buffer, uint64(sequence))
	return base64.RawURLEncoding.EncodeToString(buffer)
}

// Decode validates and converts an opaque cursor.
func Decode(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	buffer, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(buffer) != 8 {
		return 0, fmt.Errorf("invalid cursor")
	}
	sequence := binary.BigEndian.Uint64(buffer)
	if sequence > uint64(^uint64(0)>>1) {
		return 0, fmt.Errorf("invalid cursor")
	}
	return int64(sequence), nil
}
