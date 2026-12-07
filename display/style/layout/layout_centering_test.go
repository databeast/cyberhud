package layout_test

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style/layout"
	"pgregory.net/rapid"
)

// TextPixelWidth, CenterX and LayoutRows must use the same width rule as
// Metrics.TextWidth, the rule the renderer draws with. Otherwise a centred row's
// ink sits off-centre by half the gap after its last glyph.
func TestTextPixelWidthAgreesWithTextWidth(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		adv := rapid.IntRange(1, 40).Draw(rt, "advance")
		gw := rapid.IntRange(0, adv).Draw(rt, "glyphWidth") // 0 means unset
		n := rapid.IntRange(-3, 80).Draw(rt, "chars")
		m := layout.NewMetrics(adv, gw, 10, "f")

		want := m.TextWidth(strings.Repeat("x", max(n, 0)))
		if got := region(200, 100, 0).TextPixelWidth(n, m); got != want {
			rt.Fatalf("TextPixelWidth(%d) = %d, TextWidth of %d glyphs = %d", n, got, n, want)
		}
	})
}

func TestCenterXCentersTheInkNotTheAdvanceCells(t *testing.T) {
	lb := region(100, 50, 0)
	m := layout.NewMetrics(6, 5, 10, "spleen") // 10 glyphs draw 59px wide, not 60

	got := int(lb.CenterX(10, m))
	if got != 20 {
		t.Fatalf("CenterX = %d, want 20 ((100-59)/2)", got)
	}
	left, right := got, 100-got-m.TextWidth(strings.Repeat("x", 10))
	if left != 20 || right != 21 {
		t.Errorf("ink margins = %d/%d, want 20/21", left, right)
	}
}

func TestCenteredInkMarginsDifferByAtMostOnePixel(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		w := rapid.IntRange(0, 500).Draw(rt, "width")
		adv := rapid.IntRange(1, 40).Draw(rt, "advance")
		gw := rapid.IntRange(1, adv).Draw(rt, "glyphWidth")
		n := rapid.IntRange(1, 60).Draw(rt, "chars")
		m := layout.NewMetrics(adv, gw, 10, "f")
		lb := region(w, 50, 0)

		ink := m.TextWidth(strings.Repeat("x", n))
		if ink > w {
			return // wider than the region: offsets clamp to 0
		}
		for name, off := range map[string]int{
			"CenterX":    int(lb.CenterX(n, m)),
			"LayoutRows": int(lb.LayoutRows([]layout.RowInput{{TextLen: n, Font: m}}).Offsets[0]),
		} {
			left, right := off, w-off-ink
			if d := right - left; d < 0 || d > 1 {
				rt.Fatalf("%s: margins %d/%d for %dpx of ink in %dpx", name, left, right, ink, w)
			}
		}
	})
}

func TestCenterXOfNothingIsHalfTheRegion(t *testing.T) {
	m := layout.NewMetrics(6, 5, 10, "f")
	for _, n := range []int{0, -4} {
		if got := region(100, 50, 0).CenterX(n, m); got != 50 {
			t.Errorf("CenterX(%d) = %d, want 50", n, got)
		}
	}
}

func TestFitRowsKeepsAGapBetweenRowsOnTallPanels(t *testing.T) {
	// 200px of content, three 66px rows: 198px of rows leaves 2px, and the
	// 1px-between-rows fit check passes (198+2 = 200). The remaining space
	// divided by (rows+1) rounds to 0, which must not mean touching rows.
	lb := region(100, 200, 0)
	spacing, offset, visible := lb.FitRows([]int{66, 66, 66})

	if visible != 3 {
		t.Fatalf("visible = %d, want all 3", visible)
	}
	if spacing < 1 {
		t.Fatalf("spacing = %d: stacked rows would touch", spacing)
	}
	if block := 3*66 + spacing*2; block+offset > 200 {
		t.Fatalf("block of %dpx at offset %d does not fit 200px", block, offset)
	}
}

func TestFitRowsNeverTouchesRowsWhenMoreThanOneIsVisible(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		h := rapid.IntRange(0, 700).Draw(rt, "panelHeight")
		heights := rapid.SliceOfN(rapid.IntRange(1, 120), 2, 8).Draw(rt, "rows")

		spacing, _, visible := region(100, h, 0).FitRows(heights)

		if visible > 1 && spacing < 1 {
			rt.Fatalf("%d rows visible in %dpx with spacing %d", visible, h, spacing)
		}
	})
}
