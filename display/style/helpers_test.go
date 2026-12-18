package style_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"pgregory.net/rapid"
)

func TestCapabilityOrderingAndNames(t *testing.T) {
	ordered := []struct {
		c    style.Capability
		name string
	}{
		{style.MonoSlow, "mono-slow"},
		{style.MonoFast, "mono-fast"},
		{style.GrayscaleSlow, "grayscale-slow"},
		{style.GrayscaleFast, "grayscale-fast"},
		{style.ColorSlow, "color-slow"},
		{style.ColorFast, "color-fast"},
	}
	for i, tc := range ordered {
		if got := tc.c.String(); got != tc.name {
			t.Errorf("%d.String() = %q, want %q", int(tc.c), got, tc.name)
		}
		if i > 0 && !(ordered[i-1].c < tc.c) {
			t.Errorf("%s must rank above %s", tc.name, ordered[i-1].name)
		}
		parsed, err := style.ParseCapability(tc.name)
		if err != nil || parsed != tc.c {
			t.Errorf("ParseCapability(%q) = %v, %v", tc.name, parsed, err)
		}
	}
	if got := style.Capability(42).String(); got != "capability(42)" {
		t.Errorf("unknown capability prints %q", got)
	}
	if got := style.Capability(-1).String(); got != "capability(-1)" {
		t.Errorf("negative capability prints %q", got)
	}
}

func TestParseCapabilityRejectsUnknownNames(t *testing.T) {
	for _, bad := range []string{"", "color", "bogus", "mono_slow", " mono-slow"} {
		got, err := style.ParseCapability(bad)
		if err == nil {
			t.Errorf("ParseCapability(%q) accepted", bad)
			continue
		}
		if got != style.MonoSlow {
			t.Errorf("ParseCapability(%q) = %v alongside its error, want the documented MonoSlow", bad, got)
		}
	}
}

func TestStyleReportCapGap(t *testing.T) {
	cases := []struct {
		name string
		r    style.StyleReport
		want int
	}{
		{"no capability info", style.StyleReport{PanelCap: style.ColorFast, StyleCap: style.MonoSlow}, 0},
		{"exact match", style.StyleReport{HasCapInfo: true, PanelCap: style.ColorFast, StyleCap: style.ColorFast}, 0},
		{"color panel mono style", style.StyleReport{HasCapInfo: true, PanelCap: style.ColorFast, StyleCap: style.MonoSlow}, 5},
		{"one tier below", style.StyleReport{HasCapInfo: true, PanelCap: style.ColorFast, StyleCap: style.ColorSlow}, 1},
		{"style above panel never goes negative", style.StyleReport{HasCapInfo: true, PanelCap: style.MonoFast, StyleCap: style.ColorFast}, 0},
	}
	for _, tc := range cases {
		if got := tc.r.CapGap(); got != tc.want {
			t.Errorf("%s: CapGap = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// tierCatalog is the catalog a w x h region gets.
func tierCatalog(t testing.TB, w, h int) tiercatalog.Catalog {
	t.Helper()
	cat, err := tiercatalog.Build(tiercatalog.Params{PixelWidth: w, PixelHeight: h})
	if err != nil {
		t.Fatalf("build catalog %dx%d: %v", w, h, err)
	}
	return cat
}

// TierForHeight picks the largest catalog tier whose rows fit minRows deep,
// and the smallest tier when none fits.
func TestTierForHeightPicksLargestFittingTier(t *testing.T) {
	cat := tierCatalog(t, 480, 320)
	tiers := cat.Tiers()
	for _, minRows := range []int{0, 1, 2, 4, 8, 50} {
		for _, h := range []int{-10, 0, 8, 16, 40, 120, 320, 5000} {
			got := style.TierForHeight(cat, h, minRows)
			rows := max(minRows, 1)
			want := tiers[0]
			for i := len(tiers) - 1; i >= 0; i-- {
				if e := cat.Entry(tiers[i]); e.RowHeight > 0 && e.RowHeight*rows <= h {
					want = tiers[i]
					break
				}
			}
			if got != want {
				t.Errorf("TierForHeight(h=%d, minRows=%d) = %q, want %q", h, minRows, got, want)
			}
		}
	}
}

func TestTierForHeightEmptyCatalogIsSmall(t *testing.T) {
	if got := style.TierForHeight(tiercatalog.Catalog{}, 500, 1); got != tiercatalog.TierSmall {
		t.Errorf("empty catalog = %q, want %q", got, tiercatalog.TierSmall)
	}
}

func TestSecondaryTierStepsOneBelow(t *testing.T) {
	cases := map[tiercatalog.Tier]tiercatalog.Tier{
		tiercatalog.TierFull:      tiercatalog.TierHuge,
		tiercatalog.TierColossal:  tiercatalog.TierHuge,
		tiercatalog.TierHuge:      tiercatalog.TierLarge,
		tiercatalog.TierLarge:     tiercatalog.TierNormal,
		tiercatalog.TierNormal:    tiercatalog.TierSmall,
		tiercatalog.TierSmall:     tiercatalog.TierSmall,
		tiercatalog.Tier("bogus"): tiercatalog.TierSmall,
		tiercatalog.Tier(""):      tiercatalog.TierSmall,
	}
	for in, want := range cases {
		if got := style.SecondaryTier(in); got != want {
			t.Errorf("SecondaryTier(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTierForHeightNeverExceedsWhatSecondaryCanFollow(t *testing.T) {
	cat := tierCatalog(t, 480, 800)
	rapid.Check(t, func(rt *rapid.T) {
		h := rapid.IntRange(-100, 2000).Draw(rt, "height")
		primary := style.TierForHeight(cat, h, rapid.IntRange(0, 10).Draw(rt, "minRows"))
		secondary := style.SecondaryTier(primary)
		order := map[tiercatalog.Tier]int{
			tiercatalog.TierSmall: 0, tiercatalog.TierNormal: 1, tiercatalog.TierLarge: 2,
			tiercatalog.TierHuge: 3, tiercatalog.TierColossal: 4, tiercatalog.TierFull: 5,
		}
		if order[secondary] > order[primary] {
			rt.Fatalf("height %d: secondary %q is larger than primary %q", h, secondary, primary)
		}
	})
}
