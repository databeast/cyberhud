package color

import (
	"image/color"
	"testing"
)

func TestParseAcceptsPaletteNamesOnly(t *testing.T) {
	for _, in := range []string{"amber", " AMBER ", "Amber"} {
		n, err := Parse(in)
		if err != nil || n != "amber" {
			t.Errorf("Parse(%q) = %q, %v; want amber", in, n, err)
		}
		if n.RGBA() != palette["amber"] {
			t.Errorf("Parse(%q).RGBA() = %v", in, n.RGBA())
		}
	}
	for _, in := range []string{"", "  ", "amberr", "none", "accent"} {
		if n, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %q, want an error", in, n)
		}
	}
}

func TestAccentZeroValueIsUnset(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	var none Accent
	if _, ok := none.Get(); ok {
		t.Error("the zero Accent reports an accent")
	}
	if none.Or(white) != white {
		t.Error("the zero Accent does not fall back")
	}
	// A transparent accent is still an accent.
	clear := AccentOf(color.RGBA{})
	if c, ok := clear.Get(); !ok || c != (color.RGBA{}) {
		t.Errorf("AccentOf(transparent).Get() = %v, %v", c, ok)
	}
	if clear.Or(white) != (color.RGBA{}) {
		t.Error("a set transparent accent fell back")
	}
}

func TestLerpRoundsAndClamps(t *testing.T) {
	a := color.RGBA{0, 0, 0, 0}
	b := color.RGBA{255, 100, 3, 255}
	cases := []struct {
		t    float64
		want color.RGBA
	}{
		{-1, a},
		{0, a},
		{0.5, color.RGBA{128, 50, 2, 128}},
		{1, b},
		{2, b},
	}
	for _, c := range cases {
		if got := Lerp(a, b, c.t); got != c.want {
			t.Errorf("Lerp(t=%v) = %v, want %v", c.t, got, c.want)
		}
	}
}
