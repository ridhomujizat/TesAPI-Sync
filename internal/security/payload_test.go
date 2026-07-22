package security

import (
	"encoding/json"
	"testing"
)

func TestValidatePayload(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{name: "ordinary request", payload: `{"method":"GET","path":"/users/:id"}`},
		{name: "variable authorization", payload: `{"headers":{"Authorization":"{{access_token}}"}}`},
		{name: "literal authorization", payload: `{"headers":{"Authorization":"Bearer abc"}}`, wantErr: true},
		{name: "nested cookie", payload: `{"request":{"headers":[{"key":"cookie","value":"session=abc"}]}}`, wantErr: true},
		{name: "empty secret", payload: `{"secret":""}`},
		{name: "malformed", payload: `{`, wantErr: true},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := ValidatePayload(json.RawMessage(test.payload))
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidatePayload() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
