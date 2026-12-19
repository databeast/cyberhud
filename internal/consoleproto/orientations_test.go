package consoleproto

import (
	"reflect"
	"strings"
	"testing"
)

func responseFrom(s string) Response {
	lines := strings.Split(s, "\n")
	return Response{OK: true, Head: strings.TrimSpace(strings.TrimPrefix(lines[0], okWord)), Body: lines[1:]}
}

func TestFormatScreensParseOrientationsRoundTrip(t *testing.T) {
	orients := []string{"normal", "flip", "cw", "ccw"}
	rows := []ScreenRow{{Name: "main", W: 320, H: 240, Orientation: "normal"}}

	text := FormatScreens(rows, orients)
	if want := "OK\n  orientations=normal,flip,cw,ccw\n  screen=main w=320 h=240 orientation=normal"; text != want {
		t.Fatalf("FormatScreens = %q, want %q", text, want)
	}
	resp := responseFrom(text)
	if got := ParseOrientations(resp); !reflect.DeepEqual(got, orients) {
		t.Errorf("ParseOrientations = %v, want %v", got, orients)
	}
	if got := ParseScreens(resp); !reflect.DeepEqual(got, rows) {
		t.Errorf("ParseScreens = %v, want %v", got, rows)
	}
}

func TestParseOrientationsAbsent(t *testing.T) {
	if got := ParseOrientations(responseFrom(FormatScreens(nil, nil))); got != nil {
		t.Errorf("ParseOrientations of a reply without the line = %v, want nil", got)
	}
}
