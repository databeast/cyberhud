package feedkit

import (
	"encoding/json"
	"strings"
)

// ParseFields splits a comma-separated field list into trimmed, non-empty
// names. It returns nil when the list is empty.
func ParseFields(s string) []string {
	var fields []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			fields = append(fields, p)
		}
	}
	return fields
}

// PushMessage adds a received message to buf. With fields set and a JSON
// object message that has any of them, one "key: value" line per field is
// added; otherwise the message is added whole. Empty messages are dropped.
func PushMessage(buf *LineBuffer, message string, fields []string) {
	if message == "" {
		return
	}
	if lines := FilterJSON(message, fields); lines != nil {
		for _, line := range lines {
			buf.Push(line)
		}
		return
	}
	buf.Push(message)
}

// FilterJSON extracts the named fields from a JSON message. When fields is
// non-empty and msg is a valid JSON object, it returns "key: value" lines, one
// per field found, in the order of fields. The value is the raw JSON encoding
// of the field's value.
//
// It returns nil when filtering does not apply:
//   - fields is empty
//   - msg is not a valid JSON object
//   - none of the named fields exist in the message
func FilterJSON(msg string, fields []string) []string {
	if len(fields) == 0 {
		return nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(msg), &obj); err != nil {
		return nil
	}

	var result []string
	for _, key := range fields {
		raw, ok := obj[key]
		if !ok {
			continue
		}
		result = append(result, key+": "+string(raw))
	}
	return result
}
