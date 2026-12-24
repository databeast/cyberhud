package feedkit

import (
	"reflect"
	"testing"
)

func TestParseFields(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"  ", nil},
		{" , ,", nil},
		{"temp", []string{"temp"}},
		{" temp , status,, psi ", []string{"temp", "status", "psi"}},
	} {
		if got := ParseFields(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ParseFields(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFilterJSON(t *testing.T) {
	const msg = `{"temp":42,"status":"ok","nested":{"a":1}}`
	for _, tc := range []struct {
		name   string
		msg    string
		fields []string
		want   []string
	}{
		{"no fields", msg, nil, nil},
		{"fields in field order", msg, []string{"status", "temp"}, []string{`status: "ok"`, "temp: 42"}},
		{"raw nested value", msg, []string{"nested"}, []string{`nested: {"a":1}`}},
		{"missing fields skipped", msg, []string{"nope", "temp"}, []string{"temp: 42"}},
		{"no field matches", msg, []string{"nope"}, nil},
		{"not json", "alerts: link up", []string{"temp"}, nil},
		{"json array", `[1,2]`, []string{"temp"}, nil},
	} {
		if got := FilterJSON(tc.msg, tc.fields); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: FilterJSON = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPushMessage(t *testing.T) {
	b := NewLineBuffer(10)
	fields := []string{"temp"}

	PushMessage(b, "", fields)                  // dropped
	PushMessage(b, `{"temp":42,"x":1}`, fields) // filtered to one line
	PushMessage(b, "plain text", fields)        // not JSON: whole
	PushMessage(b, `{"x":1}`, fields)           // no field matches: whole
	PushMessage(b, `{"temp":1,"x":2}`, nil)     // no fields: whole
	want := []string{"temp: 42", "plain text", `{"x":1}`, `{"temp":1,"x":2}`}
	if got := b.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot = %q, want %q", got, want)
	}
}
