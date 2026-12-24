package ansitext

import (
	"image/color"
	"testing"
)

func TestParseLineSplitsRunsByColor(t *testing.T) {
	text, runs := ParseLine("a\x1b[31mbc\x1b[0md")
	if text != "abcd" {
		t.Fatalf("text = %q, want %q", text, "abcd")
	}
	want := []Segment{
		{Start: 0, Length: 1},
		{Start: 1, Length: 2, Color: named[1]},
		{Start: 3, Length: 1},
	}
	if len(runs) != len(want) {
		t.Fatalf("runs = %+v, want %+v", runs, want)
	}
	for i := range want {
		if runs[i] != want[i] {
			t.Errorf("run %d = %+v, want %+v", i, runs[i], want[i])
		}
	}
}

func TestParseLineExtendedColors(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want color.Color
	}{
		{"palette cube", "\x1b[38;5;196mx", color.RGBA{R: 255, A: 255}},
		{"palette gray", "\x1b[38;5;232mx", color.RGBA{R: 8, G: 8, B: 8, A: 255}},
		{"palette named", "\x1b[38;5;9mx", named[9]},
		{"truecolor", "\x1b[38;2;1;2;3mx", color.RGBA{R: 1, G: 2, B: 3, A: 255}},
		{"bright", "\x1b[92mx", named[10]},
		{"default", "\x1b[31;39mx", nil},
		{"bold ignored", "\x1b[1mx", nil},
		{"palette is not a named code", "\x1b[38;5;31mx", color.RGBA{G: 135, B: 175, A: 255}},
	}
	for _, tt := range tests {
		_, runs := ParseLine(tt.raw)
		if len(runs) != 1 || runs[0].Color != tt.want {
			t.Errorf("%s: runs = %+v, want one run of %v", tt.name, runs, tt.want)
		}
	}
}

func TestNonSGRSequencePassesThrough(t *testing.T) {
	const raw = "\x1b[2Jx"
	if text, _ := ParseLine(raw); text != raw {
		t.Errorf("text = %q, want %q", text, raw)
	}
}

func TestLenIgnoresColorCodes(t *testing.T) {
	if got := Len("\x1b[32mhéllo\x1b[0m"); got != 5 {
		t.Errorf("Len = %d, want 5", got)
	}
}

func TestIsPartialSGR(t *testing.T) {
	for s, want := range map[string]bool{
		"\x1b": true, "\x1b[": true, "\x1b[3": true, "\x1b[31;": true,
		"\x1b[31m": false, "\x1b[A": false, "x": false, "": false,
	} {
		if got := IsPartialSGR(s); got != want {
			t.Errorf("IsPartialSGR(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestIsReset(t *testing.T) {
	for seq, want := range map[string]bool{
		"\x1b[0m": true, "\x1b[m": true, "\x1b[39m": true,
		"\x1b[31m": false, "\x1b[1m": false,
	} {
		if got := IsReset(seq); got != want {
			t.Errorf("IsReset(%q) = %v, want %v", seq, got, want)
		}
	}
}
