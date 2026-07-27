package api

import "testing"

func TestOperatorTokenMatches(t *testing.T) {
	t.Parallel()
	if !operatorTokenMatches("Bearer correct-token", "correct-token") {
		t.Fatal("matching operator token was rejected")
	}
	if operatorTokenMatches("Bearer wrong-token", "correct-token") {
		t.Fatal("wrong operator token was accepted")
	}
	if operatorTokenMatches("", "correct-token") {
		t.Fatal("missing operator token was accepted")
	}
}
