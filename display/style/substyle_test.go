package style_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

func TestIDSubstyle(t *testing.T) {
	for _, tc := range []struct {
		id   style.ID
		want string
	}{
		{style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "overview"}, "overview"},
		{style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "Cores-Bars"}, "cores-bars"},
		{style.ID{Cap: style.ColorFast, W: 240, H: 240}, ""},
		{style.ID{Named: " Framed "}, "framed"},
	} {
		if got := tc.id.Substyle(); got != tc.want {
			t.Errorf("%+v.Substyle() = %q, want %q", tc.id, got, tc.want)
		}
	}
	if got := (style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "avg-thermo"}).Name(); got != "color-fast-320x240-avg-thermo" {
		t.Errorf("Name() = %q", got)
	}
}

// substyled is a panel-grid style of sub-style sub, sized as its identity
// states.
func substyled(c style.Capability, w, h int, sub string) fakeStyle {
	s := grid(c, w, h)
	s.id.Sub = sub
	return s
}

// A chosen sub-style picks, per region, its style that fits the region best;
// a region none of them fits gets the automatic choice.
func TestResolveStyleSubstylePerRegion(t *testing.T) {
	quiet(t)
	r := newReg(
		grid(style.ColorFast, 160, 120),
		grid(style.ColorFast, 320, 240),
		substyled(style.ColorFast, 160, 120, "bars"),
		substyled(style.ColorFast, 320, 240, "bars"),
		substyled(style.ColorFast, 320, 240, "focus"),
	)
	hints := func(w, h int) textlayout.TextHints {
		return textlayout.TextHints{PixelWidth: w, PixelHeight: h, Capability: style.ColorFast}
	}

	cases := []struct {
		w, h       int
		sub        string
		wantStyle  string
		wantReason string
	}{
		{320, 240, "bars", "color-fast-320x240-bars", "substyle"},
		{160, 120, "bars", "color-fast-160x120-bars", "substyle"},
		{160, 120, "focus", "color-fast-160x120", "fitness"}, // focus does not fit: fall back
		{320, 240, "", "color-fast-320x240", "fitness"},
	}
	for _, c := range cases {
		res := style.ResolveStyle(r, hints(c.w, c.h), "wifi", c.sub)
		if got := res.Style.ID().Name(); got != c.wantStyle || res.Reason != c.wantReason {
			t.Errorf("%dx%d substyle %q: got (%s, %s), want (%s, %s)", c.w, c.h, c.sub, got, res.Reason, c.wantStyle, c.wantReason)
		}
	}
}
