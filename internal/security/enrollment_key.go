package security

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const enrollmentKeyPrefix = "tesapi-ek1"

// EnrollmentKey is the validated non-secret metadata carried by a TesAPI bootstrap key.
type EnrollmentKey struct {
	BootstrapID   string
	WorkspaceName string
	ExpiresAt     time.Time
	SecretHash    [32]byte
}

type enrollmentKeyPayload struct {
	Version       int    `json:"v"`
	BootstrapID   string `json:"id"`
	WorkspaceName string `json:"name"`
	ExpiresAt     int64  `json:"exp"`
}

// ParseEnrollmentKey validates a short-lived TesAPI bootstrap key without retaining its secret.
func ParseEnrollmentKey(value string, now time.Time) (EnrollmentKey, error) {
	parts := strings.Split(strings.TrimSpace(value), ".")
	if len(parts) != 3 || parts[0] != enrollmentKeyPrefix {
		return EnrollmentKey{}, fmt.Errorf("invalid enrollment key format")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(payloadBytes) > 1024 {
		return EnrollmentKey{}, fmt.Errorf("invalid enrollment key payload")
	}
	secret, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(secret) != 32 {
		return EnrollmentKey{}, fmt.Errorf("invalid enrollment key secret")
	}
	var payload enrollmentKeyPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil || payload.Version != 1 {
		return EnrollmentKey{}, fmt.Errorf("unsupported enrollment key")
	}
	payload.WorkspaceName = strings.TrimSpace(payload.WorkspaceName)
	if _, err := uuid.Parse(payload.BootstrapID); err != nil {
		return EnrollmentKey{}, fmt.Errorf("invalid enrollment key ID")
	}
	if len(payload.WorkspaceName) < 1 || len(payload.WorkspaceName) > 120 {
		return EnrollmentKey{}, fmt.Errorf("invalid workspace name")
	}
	expiresAt := time.Unix(payload.ExpiresAt, 0)
	if !expiresAt.After(now) || expiresAt.After(now.Add(30*time.Minute)) {
		return EnrollmentKey{}, fmt.Errorf("enrollment key is expired or has an invalid expiry")
	}
	return EnrollmentKey{
		BootstrapID: payload.BootstrapID, WorkspaceName: payload.WorkspaceName,
		ExpiresAt: expiresAt, SecretHash: TokenHash(parts[2]),
	}, nil
}
