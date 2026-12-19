package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style"
)

func TestLogStyleSelection_LogsPinsOncePerChange(t *testing.T) {
	var lines []string
	rr := NewRegionRenderer(nil, WithLogf(func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}))
	pinLines := func() []string {
		var out []string
		for _, l := range lines {
			if strings.Contains(l, "pins=") {
				out = append(out, l)
			}
		}
		return out
	}

	rep := style.StyleReport{Name: "hero", Pins: []string{"hero device icon"}}
	rr.logStyleSelection("main", "dashboard", rep)
	rr.logStyleSelection("main", "dashboard", rep)
	got := pinLines()
	want := `style: region=main mode=dashboard pins=["hero device icon"]`
	if len(got) != 1 || got[0] != want {
		t.Fatalf("pin lines = %q, want exactly [%q]", got, want)
	}

	rep.Pins = []string{"hero device icon", "scene text"}
	rr.logStyleSelection("main", "dashboard", rep)
	rr.logStyleSelection("main", "dashboard", rep)
	if got := pinLines(); len(got) != 2 {
		t.Fatalf("after pins changed, pin lines = %q, want 2", got)
	}

	lines = nil
	rr.logStyleSelection("other", "dashboard", style.StyleReport{Name: "plain"})
	if got := pinLines(); len(got) != 0 {
		t.Fatalf("no pins must log no pins line, got %q", got)
	}
}
