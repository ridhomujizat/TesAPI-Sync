package security

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

var sensitiveKeys = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
	"x-api-key":           {},
	"api-key":             {},
	"apikey":              {},
	"password":            {},
	"secret":              {},
	"token":               {},
}

// ValidatePayload rejects malformed JSON and obvious literal credentials.
func ValidatePayload(payload json.RawMessage) error {
	if len(payload) == 0 || bytes.Equal(payload, []byte("null")) {
		return nil
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return fmt.Errorf("payload must be valid JSON: %w", err)
	}
	return scan(value, "payload")
}

func scan(value any, path string) error {
	switch typed := value.(type) {
	case map[string]any:
		if key, ok := typed["key"].(string); ok {
			if _, sensitive := sensitiveKeys[strings.ToLower(strings.TrimSpace(key))]; sensitive && containsLiteral(typed["value"]) {
				return fmt.Errorf("%s.value contains a sensitive literal", path)
			}
		}
		for key, child := range typed {
			normalized := strings.ToLower(strings.TrimSpace(key))
			if _, sensitive := sensitiveKeys[normalized]; sensitive && containsLiteral(child) {
				return fmt.Errorf("%s.%s contains a sensitive literal", path, key)
			}
			if err := scan(child, path+"."+key); err != nil {
				return err
			}
		}
	case []any:
		for index, child := range typed {
			if err := scan(child, fmt.Sprintf("%s[%d]", path, index)); err != nil {
				return err
			}
		}
	}
	return nil
}

func containsLiteral(value any) bool {
	text, ok := value.(string)
	if !ok {
		return value != nil
	}
	text = strings.TrimSpace(text)
	return text != "" && (!strings.HasPrefix(text, "{{") || !strings.HasSuffix(text, "}}"))
}
