package cursor

import "testing"

func TestCursorRoundTrip(t *testing.T) {
	t.Parallel()
	for _, sequence := range []int64{0, 1, 42, 1<<62 - 1} {
		sequence := sequence
		t.Run(Encode(sequence), func(t *testing.T) {
			t.Parallel()
			decoded, err := Decode(Encode(sequence))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if decoded != sequence {
				t.Fatalf("Decode() = %d, want %d", decoded, sequence)
			}
		})
	}
}

func TestDecodeRejectsInvalidCursor(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"a", "not-base64!", "___________"} {
		if _, err := Decode(value); err == nil {
			t.Fatalf("Decode(%q) succeeded, want error", value)
		}
	}
}
