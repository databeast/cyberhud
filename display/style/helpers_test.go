package style_test

import (
	"reflect"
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

func TestTierForHeightThresholds(t *testing.T) {
	cases := []struct {
		h    int
		want tiercatalog.Tier
	}{
		{-10, tiercatalog.TierSmall}, {0, tiercatalog.TierSmall}, {127, tiercatalog.TierSmall},
		{128, tiercatalog.TierNormal}, {239, tiercatalog.TierNormal},
		{240, tiercatalog.TierLarge}, {399, tiercatalog.TierLarge},
		{400, tiercatalog.TierHuge}, {599, tiercatalog.TierHuge},
		{600, tiercatalog.TierColossal}, {5000, tiercatalog.TierColossal},
	}
	for _, tc := range cases {
		if got := style.TierForHeight(tc.h); got != tc.want {
			t.Errorf("TierForHeight(%d) = %q, want %q", tc.h, got, tc.want)
		}
	}
}

func TestSecondaryTierStepsOneBelow(t *testing.T) {
	cases := map[tiercatalog.Tier]tiercatalog.Tier{
		tiercatalog.TierFull:       tiercatalog.TierHuge,
		tiercatalog.TierFullsize:   tiercatalog.TierHuge, // alias of TierFull
		tiercatalog.TierColossal:   tiercatalog.TierHuge,
		tiercatalog.TierHuge:       tiercatalog.TierLarge,
		tiercatalog.TierLarge:      tiercatalog.TierNormal,
		tiercatalog.TierNormal:     tiercatalog.TierSmall,
		tiercatalog.TierSmall:      tiercatalog.TierSmall,
		tiercatalog.Tier("bogus"):  tiercatalog.TierSmall,
		tiercatalog.Tier(""):       tiercatalog.TierSmall,
	}
	for in, want := range cases {
		if got := style.SecondaryTier(in); got != want {
			t.Errorf("SecondaryTier(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTierForHeightNeverExceedsWhatSecondaryCanFollow(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		h := rapid.IntRange(-100, 2000).Draw(rt, "height")
		primary := style.TierForHeight(h)
		secondary := style.SecondaryTier(primary)
		order := map[tiercatalog.Tier]int{
			tiercatalog.TierSmall: 0, tiercatalog.TierNormal: 1, tiercatalog.TierLarge: 2,
			tiercatalog.TierHuge: 3, tiercatalog.TierColossal: 4,
		}
		if order[secondary] > order[primary] {
			rt.Fatalf("height %d: secondary %q is larger than primary %q", h, secondary, primary)
		}
	})
}

func TestAllEmptyItems(t *testing.T) {
	cases := []struct {
		items []string
		want  bool
	}{
		{nil, true},
		{[]string{}, true},
		{[]string{""}, true},
		{[]string{"", "", ""}, true},
		{[]string{" "}, false}, // whitespace is content
		{[]string{"", "x"}, false},
		{[]string{"x", ""}, false},
	}
	for _, tc := range cases {
		if got := style.AllEmptyItems(tc.items); got != tc.want {
			t.Errorf("AllEmptyItems(%q) = %v, want %v", tc.items, got, tc.want)
		}
	}
}

func TestGuardEmptyItems(t *testing.T) {
	vd := style.ViewData{}
	style.GuardEmptyItems(&vd)
	if !reflect.DeepEqual(vd.Items, []string{""}) {
		t.Errorf("nil Items -> %q, want a single empty row", vd.Items)
	}

	vd = style.ViewData{Items: []string{}}
	style.GuardEmptyItems(&vd)
	if !reflect.DeepEqual(vd.Items, []string{""}) {
		t.Errorf("empty Items -> %q, want a single empty row", vd.Items)
	}

	vd = style.ViewData{Items: []string{"a", "b"}}
	style.GuardEmptyItems(&vd)
	if !reflect.DeepEqual(vd.Items, []string{"a", "b"}) {
		t.Errorf("non-empty Items were changed to %q", vd.Items)
	}
}

func TestMaxItemLenCountsBytes(t *testing.T) {
	if got := style.MaxItemLen(nil); got != 0 {
		t.Errorf("nil = %d", got)
	}
	if got := style.MaxItemLen([]string{"ab", "abcd", "abc"}); got != 4 {
		t.Errorf("= %d, want 4", got)
	}
	if got := style.MaxItemLen([]string{"", ""}); got != 0 {
		t.Errorf("empty strings = %d", got)
	}
	if got := style.MaxItemLen([]string{"\u00e9"}); got != 2 {
		t.Errorf("a two-byte rune = %d, documented as a byte length of 2", got)
	}
}

func TestClampListCases(t *testing.T) {
	cases := []struct {
		name                                  string
		cursor, top, visible, count           int
		wantCursor, wantTop                   int
	}{
		{"empty list", 5, 3, 4, 0, 0, 0},
		{"negative count", 5, 3, 4, -2, 0, 0},
		{"negative cursor", -3, 0, 4, 10, 0, 0},
		{"cursor past end", 99, 0, 4, 10, 9, 6},
		{"cursor above window scrolls up", 2, 5, 4, 10, 2, 2},
		{"cursor below window scrolls down", 8, 0, 4, 10, 8, 5},
		{"cursor on last visible row", 3, 0, 4, 10, 3, 0},
		{"cursor one past last visible row", 4, 0, 4, 10, 4, 1},
		{"unbounded window keeps top", 8, 2, 0, 10, 8, 2},
		{"negative window keeps top", 8, 2, -1, 10, 8, 2},
		{"negative top corrected", 1, -4, 4, 10, 1, 0},
		{"single item", 7, 7, 3, 1, 0, 0},
	}
	for _, tc := range cases {
		c, top := style.ClampList(tc.cursor, tc.top, tc.visible, tc.count)
		if c != tc.wantCursor || top != tc.wantTop {
			t.Errorf("%s: ClampList(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
				tc.name, tc.cursor, tc.top, tc.visible, tc.count, c, top, tc.wantCursor, tc.wantTop)
		}
	}
}

func TestClampListInvariants(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		cursor := rapid.IntRange(-50, 150).Draw(rt, "cursor")
		top := rapid.IntRange(-50, 150).Draw(rt, "top")
		visible := rapid.IntRange(-3, 20).Draw(rt, "visible")
		count := rapid.IntRange(-3, 120).Draw(rt, "count")

		c, tp := style.ClampList(cursor, top, visible, count)

		if count <= 0 {
			if c != 0 || tp != 0 {
				rt.Fatalf("empty list gave (%d,%d)", c, tp)
			}
			return
		}
		if c < 0 || c >= count {
			rt.Fatalf("cursor %d outside [0,%d)", c, count)
		}
		if tp < 0 || tp > c {
			rt.Fatalf("top %d not within [0,cursor=%d]", tp, c)
		}
		if visible > 0 && c >= tp+visible {
			rt.Fatalf("cursor %d falls outside the window [%d,%d)", c, tp, tp+visible)
		}
		// Idempotent: clamping a clamped pair changes nothing.
		c2, t2 := style.ClampList(c, tp, visible, count)
		if c2 != c || t2 != tp {
			rt.Fatalf("not idempotent: (%d,%d) -> (%d,%d)", c, tp, c2, t2)
		}
	})
}
