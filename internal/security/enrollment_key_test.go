package security

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestParseEnrollmentKey(t *testing.T) {
	t.Parallel()
	now := time.Unix(1_800_000_000, 0)
	payload := fmt.Sprintf(`{"v":1,"id":%q,"name":"Mobile API","exp":%d}`, uuid.NewString(), now.Add(15*time.Minute).Unix())
	secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	key := "tesapi-ek1." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + secret
	parsed, err := ParseEnrollmentKey(key, now)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.WorkspaceName != "Mobile API" {
		t.Fatalf("workspace name = %q", parsed.WorkspaceName)
	}
	if _, err := ParseEnrollmentKey(key, now.Add(16*time.Minute)); err == nil {
		t.Fatal("expired key was accepted")
	}
}
