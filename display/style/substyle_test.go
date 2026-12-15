package style_test

import (
	"slices"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

func TestSubstyleOf(t *testing.T) {
	for name, want := range map[string]string{
		"color-fast-240x240-overview":   "overview",
		"mono-slow-128x64-cores-bars":   "cores-bars",
		"color-fast-240x240":            "",
		" Grayscale-Slow-296x128 ":      "",
		"framed":                        "framed",
		"list":                          "list",
		"color-fast-320x240-avg-thermo": "avg-thermo",
	} {
		if got := style.SubstyleOf(name); got != want {
			t.Errorf("SubstyleOf(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestRegistrySubstyles(t *testing.T) {
	r := newReg(
		fakeStyle{name: "color-fast-240x240"},
		fakeStyle{name: "color-fast-240x240-bars"},
		fakeStyle{name: "mono-fast-128x64-bars"},
		fakeStyle{name: "color-fast-240x240-focus"},
		fakeStyle{name: "framed"},
	)
	if got, want := r.Substyles(), []string{"bars", "focus", "framed"}; !slices.Equal(got, want) {
		t.Errorf("Substyles() = %v, want %v", got, want)
	}
	if got := r.NormalizeSubstyle(" BARS "); got != "bars" {
		t.Errorf("NormalizeSubstyle(BARS) = %q", got)
	}
	if got := r.NormalizeSubstyle("color-fast-240x240-bars"); got != "" {
		t.Errorf("a full style name normalized to %q, want automatic", got)
	}
}

// A chosen sub-style picks, per region, its style that fits the region best;
// a region none of them fits gets the automatic choice.
func TestResolveStyleSubstylePerRegion(t *testing.T) {
	quiet(t)
	sized := func(name string, w, h int) fakeStyle {
		return fakeStyle{name: name, eval: true, reqs: style.SurfaceRequirements{MinWidth: w, MinHeight: h}}
	}
	r := newReg(
		sized("color-fast-160x120", 160, 120),
		sized("color-fast-320x240", 320, 240),
		sized("color-fast-160x120-bars", 160, 120),
		sized("color-fast-320x240-bars", 320, 240),
		sized("color-fast-320x240-focus", 320, 240),
	)
	hints := func(w, h int) textlayout.TextHints { return textlayout.TextHints{PixelWidth: w, PixelHeight: h} }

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
		s, reason := style.ResolveStyle(r, hints(c.w, c.h), "wifi", c.sub)
		if s.Name() != c.wantStyle || reason != c.wantReason {
			t.Errorf("%dx%d substyle %q: got (%s, %s), want (%s, %s)", c.w, c.h, c.sub, s.Name(), reason, c.wantStyle, c.wantReason)
		}
	}
}
