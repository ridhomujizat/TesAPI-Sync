package security

import "testing"

func TestNewToken(t *testing.T) {
	t.Parallel()
	first, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken() error = %v", err)
	}
	second, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken() second error = %v", err)
	}
	if len(first) != 43 {
		t.Fatalf("NewToken() length = %d, want 43", len(first))
	}
	if first == second {
		t.Fatal("NewToken() returned duplicate credentials")
	}
	if TokenHash(first) == TokenHash(second) {
		t.Fatal("TokenHash() returned duplicate hashes for different credentials")
	}
}
