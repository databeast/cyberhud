package consoleproto

import (
	"reflect"
	"strings"
	"testing"
)

func TestModesRoundTripOptionGroups(t *testing.T) {
	want := []ModeRegion{{
		ID:      "main.0",
		Current: "clock",
		Modes: []ModeRow{{
			ID:      "clock",
			Title:   "Clock",
			Summary: "Time",
			Options: []OptionRow{
				{Key: "substyle", Type: "string", Default: "", Summary: "Look", Allowed: []string{"odometer", "plain"}},
				{Key: "border_enabled", Type: "string", Default: "auto", Summary: "Frame", Group: "Border"},
			},
		}},
	}}
	text := FormatModes(want)
	if !strings.Contains(text, `group="Border"`) && !strings.Contains(text, "group=Border") {
		t.Fatalf("formatted modes carry no group: %s", text)
	}
	lines := strings.Split(text, "\n")
	ok, head, err := ParseFirstLine(lines[0])
	if err != nil || !ok {
		t.Fatalf("first line %q: ok=%v err=%v", lines[0], ok, err)
	}
	got := ParseModes(Response{OK: true, Head: head, Body: lines[1:]})
	if len(got) != 1 || len(got[0].Modes) != 1 {
		t.Fatalf("parsed %+v", got)
	}
	var groups []string
	for _, o := range got[0].Modes[0].Options {
		groups = append(groups, o.Key+"="+o.Group)
	}
	if want := []string{"substyle=", "border_enabled=Border"}; !reflect.DeepEqual(groups, want) {
		t.Fatalf("option groups = %v, want %v", groups, want)
	}
}
